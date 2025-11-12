package es256

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	jwtgo "github.com/golang-jwt/jwt/v4"

	"github.com/kajirita2002/sns/go/pkg/featureflag"
	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/jwt/featureflagid"
	"github.com/kajirita2002/sns/go/pkg/log"
)

const (
	headerKeyIDKey       = "kid" // https://tools.ietf.org/html/rfc7515#section-4.1.4
	userTokenIssuerKey   = "iss" // https://tools.ietf.org/html/rfc7519#section-4.1.1
	userTokenSubjectKey  = "sub" // https://tools.ietf.org/html/rfc7519#section-4.1.2
	userTokenExpireAtKey = "exp" // https://tools.ietf.org/html/rfc7519#section-4.1.4
	userTokenDeviceIDKey = "dev" // custom key
)

var (
	ErrSign                    = errors.New("sign error")
	ErrParseToken              = errors.New("parse token error")
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")
	ErrUnsupportedFormat       = errors.New("unsupported format")
	ErrInvalidClaims           = errors.New("invalid claim values")
	ErrInvalidIssuer           = errors.New("invalid issuer")
	ErrInvalidPublicKey        = errors.New("invalid public key")
	ErrFailedGetCertificate    = errors.New("failed to get certificate")
	ErrInvalidCertificate      = errors.New("invalid certificate")
	ErrNotFoundPublicKey       = errors.New("public key not found")
	ErrNotFoundKeyID           = errors.New("key id not found")
)

type (
	Issuer           string
	IssuerPrefix     string
	ExpireDuration   int64
	TokenJitterRange int64
	PrivateKey       string
	PublicKey        string
	CrtURL           string
	CrtCommonName    string
	RootCACrtURL     string
)

type Generator struct {
	signingMethod jwtgo.SigningMethod
	privateKey    *ecdsa.PrivateKey
	issuer        Issuer
	keyID         string
	timeNow       func() time.Time
	exp           func() time.Duration
}

func jitter(base, jitter time.Duration) func() time.Duration {
	return func() time.Duration {
		// this case has no need to use crypto package because this random number is not critical
		//nolint:gosec
		return base + time.Duration(rand.Int63n(int64(jitter)))
	}
}

func NewGenerator(
	privateKeyPEM PrivateKey, issuer Issuer, expireDuration ExpireDuration, tokenJitterRange TokenJitterRange, timeNow func() time.Time,
) (*Generator, error) {
	block, _ := pem.Decode([]byte(privateKeyPEM))
	parsedKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum224([]byte(privateKeyPEM))
	jitterBase := time.Duration(expireDuration) * time.Second
	jitterRange := time.Duration(tokenJitterRange) * time.Second
	return &Generator{
		signingMethod: jwtgo.SigningMethodES256,
		privateKey:    parsedKey,
		issuer:        issuer,
		keyID:         fmt.Sprintf("%x", sum), //nolint:perfsprint
		exp:           jitter(jitterBase, jitterRange),
		timeNow:       timeNow,
	}, nil
}

func (c *Generator) Generate(_ context.Context, userID, deviceID string) (string, error) {
	mc := jwtgo.MapClaims{
		userTokenIssuerKey:   c.issuer,
		userTokenSubjectKey:  userID,
		userTokenExpireAtKey: c.timeNow().Unix() + int64(c.exp().Seconds()),
		userTokenDeviceIDKey: deviceID,
	}

	token := jwtgo.NewWithClaims(c.signingMethod, mc)
	token.Header[headerKeyIDKey] = c.keyID
	signed, err := token.SignedString(c.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to generate jwt: %w", err)
	}
	return signed, nil
}

type Parser struct {
	ks             KeySource
	signingMethod  jwtgo.SigningMethod
	IssuerPrefix   IssuerPrefix
	featureFlagger featureflag.Evaluator
}

func NewParser(ks KeySource, issuerPrefix IssuerPrefix, featureFlagger featureflag.Evaluator) (*Parser, error) {
	return &Parser{
		signingMethod:  jwtgo.SigningMethodES256,
		ks:             ks,
		IssuerPrefix:   issuerPrefix,
		featureFlagger: featureFlagger,
	}, nil
}

func (c *Parser) Parse(ctx context.Context, token string) (jwt.Claims, error) { //nolint:gocyclo
	t, err := jwtgo.Parse(token, func(t *jwtgo.Token) (interface{}, error) {
		if t.Method.Alg() != c.signingMethod.Alg() {
			return nil, fmt.Errorf("alg=%s, expect=%v: %w", t.Method.Alg(), c.signingMethod.Alg(), ErrUnexpectedSigningMethod)
		}
		kid, ok := t.Header[headerKeyIDKey]
		if !ok {
			return jwt.Claims{}, ErrNotFoundKeyID
		}
		pubKey := c.ks.Key(kid.(string)) //nolint:forcetypeassert
		if pubKey == nil {
			return jwt.Claims{}, ErrNotFoundPublicKey
		}
		return pubKey, nil
	})
	if err != nil {
		// see:https://abema.esa.io/posts/35254
		var ve *jwtgo.ValidationError
		if !errors.As(err, &ve) || ve.Errors != jwtgo.ValidationErrorExpired {
			return jwt.Claims{}, fmt.Errorf("failed to parse token %s: %w", err.Error(), ErrParseToken)
		}
	}
	mc, ok := t.Claims.(jwtgo.MapClaims)
	if !ok {
		return jwt.Claims{}, fmt.Errorf("claims=%#v %s: %w", t.Claims, err.Error(), ErrParseToken)
	}
	iss := mc[userTokenIssuerKey]
	sub := mc[userTokenSubjectKey]
	exp := mc[userTokenExpireAtKey]
	dev := mc[userTokenDeviceIDKey]
	if iss == nil || sub == nil || exp == nil || dev == nil {
		return jwt.Claims{},
			fmt.Errorf("iss=%v, sub=%v, exp=%v, dev=%v %w", iss, sub, exp, dev, ErrInvalidClaims)
	}
	// モードの判定にuserIDが必要なため、ここでエラー判定を行う。
	if err != nil && !c.jwtNoExpiryMode(ctx, sub.(string)) { //nolint:forcetypeassert
		return jwt.Claims{}, fmt.Errorf("failed to parse token %s: %w", err.Error(), ErrParseToken)
	}
	if !strings.HasPrefix(iss.(string), string(c.IssuerPrefix)) { //nolint:forcetypeassert
		return jwt.Claims{}, fmt.Errorf("invalid issuer iss=%v: %w", iss, ErrInvalidIssuer)
	}
	return jwt.Claims{
		UserID:   sub.(string), //nolint:forcetypeassert
		DeviceID: dev.(string), //nolint:forcetypeassert
	}, nil
}

func (c *Parser) jwtNoExpiryMode(ctx context.Context, userID string) bool {
	actor := featureflag.NewActor(userID)
	return c.featureFlagger.Bool(ctx, actor, featureflagid.EnableNoExpiryMode)
}

// TODO: 2026年6月27日までは、issuerのバージョンが古い場合、jwtの有効期限をチェックしない。
// Reference: https://abema.slack.com/archives/C07UZNVCNUW/p1751274941300629
/*
func (c *Parser) shouldCheckExpiry(issuer string) bool {
	switch issuer {
	case "dev-auth.sns/v3", "auth.sns/v2":
		return true
	default:
		return false
	}
}
*/

type KeySource interface {
	Key(kid string) *ecdsa.PublicKey
}

const (
	refreshInterval = 10 * time.Second
	httpTimeout     = 10 * time.Second
	httpMaxRetry    = 3
)

type httpKeySource struct {
	caURL      string
	keyURL     string
	cPool      *x509.CertPool
	cli        *client
	mu         sync.RWMutex
	cachedKeys map[string]*ecdsa.PublicKey
	expiresAt  time.Time
	commonName string
	// not return error when fails to get certificates
	// default false
	ignoreCertificateError bool
	logger                 log.Logger
}

type client struct {
	cli      *http.Client
	maxRetry int
}

func (c *client) get(url string) (*http.Response, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil) //nolint:noctx
	if err != nil {
		return nil, err
	}

	var retryCount int
	for {
		retryCount++
		resp, err := c.cli.Do(req)
		if !c.shouldRetry(resp, err) {
			return resp, err
		}
		if retryCount > c.maxRetry {
			return resp, err
		}
	}
}

func (c *client) shouldRetry(resp *http.Response, err error) bool {
	if errors.Is(err, syscall.ECONNRESET) {
		return true
	}
	if resp != nil && resp.StatusCode >= http.StatusInternalServerError {
		return true
	}
	return false
}

type KeySourceOption func(*httpKeySource)

func IgnoreCertificateError() KeySourceOption {
	return func(ks *httpKeySource) {
		ks.ignoreCertificateError = true
	}
}

func NewHTTPKeySource(caURL RootCACrtURL, crtURL CrtURL, cn CrtCommonName, opts ...KeySourceOption) (*httpKeySource, func(), error) { //nolint:golint,lll,revive
	hc := &http.Client{
		Timeout: httpTimeout,
	}
	ks := &httpKeySource{
		caURL:      string(caURL),
		keyURL:     string(crtURL),
		cli:        &client{cli: hc, maxRetry: httpMaxRetry},
		commonName: string(cn),
		logger:     log.New(),
	}

	for _, opt := range opts {
		opt(ks)
	}

	// can ignore startup error. it will be retried periodically
	if err := ks.loadCACertificate(); err != nil && !ks.ignoreCertificateError {
		return nil, nil, fmt.Errorf("failed to load CA certificate: %w", err)
	}
	if err := ks.loadPublicKeys(context.Background()); err != nil && !ks.ignoreCertificateError {
		return nil, nil, fmt.Errorf("failed to load public keys: %w", err)
	}

	// refresh periodically
	ctx, cancel := context.WithCancel(context.Background())
	go ks.refreshKeys(ctx)

	return ks, cancel, nil
}

func (ks *httpKeySource) Key(kid string) *ecdsa.PublicKey {
	ks.mu.RLock()
	defer ks.mu.RUnlock()
	key, ok := ks.cachedKeys[kid]
	if !ok {
		return nil
	}
	return key
}

func (ks *httpKeySource) loadCACertificate() error {
	resp, err := ks.cli.get(ks.caURL)
	if err != nil {
		return fmt.Errorf("http get error: %w: %w", err, ErrFailedGetCertificate)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d: %w", resp.StatusCode, ErrFailedGetCertificate)
	}

	if ct := resp.Header.Get("Content-Type"); ct != "application/octet-stream" {
		return fmt.Errorf("unexpected content type: %s: %w", ct, ErrFailedGetCertificate)
	}

	caCert, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read body: %w: %w", err, ErrFailedGetCertificate)
	}

	roots := x509.NewCertPool()
	if ok := roots.AppendCertsFromPEM(caCert); !ok {
		return fmt.Errorf("failed to append cert: %w", ErrInvalidCertificate)
	}
	ks.cPool = roots
	return nil
}

func (ks *httpKeySource) isExpired() bool {
	ks.mu.RLock()
	defer ks.mu.RUnlock()
	return ks.expiresAt.Before(time.Now())
}

func (ks *httpKeySource) loadPublicKeys(ctx context.Context) error {
	if !ks.isExpired() {
		return nil
	}

	resp, err := ks.cli.get(ks.keyURL)
	if err != nil {
		return fmt.Errorf("http get error: %w: %w", err, ErrFailedGetCertificate)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d: %w", resp.StatusCode, ErrFailedGetCertificate)
	}

	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		return fmt.Errorf("unexpected content type: %s: %w", ct, ErrFailedGetCertificate)
	}

	crts := struct {
		Certificates map[string]string `json:"certificates"`
	}{}
	err = json.NewDecoder(resp.Body).Decode(&crts)
	if err != nil {
		return fmt.Errorf("failed to decode: %w: %w", err, ErrFailedGetCertificate)
	}

	keys := make(map[string]*ecdsa.PublicKey, len(crts.Certificates))

	for kid, pCert := range crts.Certificates {
		pk, err := ks.parsePublicKey([]byte(pCert))
		if err != nil {
			ks.logger.Error(ctx, "es256: failed to parse public key", log.Error(err))
			continue
		}
		keys[kid] = pk
	}
	ks.mu.Lock()
	defer ks.mu.Unlock()
	ks.cachedKeys = keys
	if ma := findMaxAge(resp.Header); ma != 0 {
		ks.expiresAt = time.Now().Add(ma)
	}
	return nil
}

func (ks *httpKeySource) refreshKeys(ctx context.Context) {
	ticker := time.NewTicker(refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := ks.loadPublicKeys(ctx)
			if err != nil {
				ks.logger.Error(ctx, "keySource: failed to load public key", log.Error(err))
			}
		case <-ctx.Done():
			return
		}
	}
}

func (ks *httpKeySource) parsePublicKey(key []byte) (*ecdsa.PublicKey, error) {
	publicKeyBlock, _ := pem.Decode(key)
	if publicKeyBlock == nil {
		return nil, fmt.Errorf("failed to decode PEM: %w", ErrInvalidCertificate)
	}
	if publicKeyBlock.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("public key block type is invalid: %w", ErrInvalidCertificate)
	}

	cert, err := x509.ParseCertificate(publicKeyBlock.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse certificate: %w: %w", err, ErrInvalidCertificate)
	}
	opt := x509.VerifyOptions{
		Roots: ks.cPool,
		KeyUsages: []x509.ExtKeyUsage{
			x509.ExtKeyUsageClientAuth,
		},
	}
	_, err = cert.Verify(opt)
	if err != nil {
		return nil, fmt.Errorf("failed to verify certificate: %w: %w", err, ErrInvalidCertificate)
	}
	if cert.Subject.CommonName != ks.commonName {
		return nil, fmt.Errorf("common name is invalid: %w", ErrInvalidPublicKey)
	}
	pk, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("this is not ECDSA public key: %w", ErrInvalidPublicKey)
	}
	return pk, nil
}

func findMaxAge(header http.Header) time.Duration {
	cc := header.Get("Cache-Control")
	for _, value := range strings.Split(cc, ", ") {
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, "max-age") {
			sep := strings.Index(value, "=")
			if sep == -1 {
				return 0
			}
			seconds, err := strconv.ParseInt(value[sep+1:], 10, 64)
			if err != nil {
				return 0
			}
			duration := time.Duration(seconds) * time.Second
			return duration
		}
	}
	return 0
}
