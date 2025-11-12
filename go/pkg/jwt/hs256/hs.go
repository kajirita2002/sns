package hs256

import (
	"context"
	"errors"
	"fmt"

	jwtgo "github.com/golang-jwt/jwt/v4"

	"github.com/kajirita2002/sns/go/pkg/jwt"
)

const (
	userTokenIssuerKey   = "iss" // https://tools.ietf.org/html/rfc7519#section-4.1.1
	userTokenSubjectKey  = "sub" // https://tools.ietf.org/html/rfc7519#section-4.1.2
	userTokenExpireAtKey = "exp" // https://tools.ietf.org/html/rfc7519#section-4.1.4
	userTokenDeviceIDKey = "dev" // custom key

	userTokenExpireAt = 2147483647 // 2038-01-19T03:14:07 (equal to math.MaxInt32)
)

var (
	ErrParseToken              = errors.New("parse token error")
	ErrUnexpectedSigningMethod = errors.New("unexpected signing method")
	ErrUnsupportedFormat       = errors.New("unsupported format")
	ErrInvalidClaims           = errors.New("invalid claim values")
	ErrInvalidIssuer           = errors.New("invalid issuer")
)

type (
	SecretKey string
	Issuer    string
)

type Parser struct {
	skey   SecretKey
	issuer Issuer
}

func NewParser(skey SecretKey, issuer Issuer) *Parser {
	return &Parser{
		skey:   skey,
		issuer: issuer,
	}
}

func (p *Parser) Parse(_ context.Context, token string) (jwt.Claims, error) {
	t, err := jwtgo.Parse(token, p.userTokenKey)
	if err != nil {
		return jwt.Claims{}, fmt.Errorf("failed to parse token %s: %w", err.Error(), ErrParseToken)
	}

	mc, ok := t.Claims.(jwtgo.MapClaims)
	if !ok {
		return jwt.Claims{}, fmt.Errorf("claims=%#v: %w", t.Claims, ErrParseToken)
	}

	iss := mc[userTokenIssuerKey]
	sub := mc[userTokenSubjectKey]
	exp := mc[userTokenExpireAtKey]
	dev := mc[userTokenDeviceIDKey]

	if iss == nil || sub == nil || exp == nil || dev == nil {
		return jwt.Claims{},
			fmt.Errorf("iss=%v, sub=%v, exp=%v, dev=%v: %w", iss, sub, exp, dev, ErrInvalidClaims)
	}
	if iss != string(p.issuer) {
		return jwt.Claims{}, fmt.Errorf("invalid issuer iss=%v: %w", iss, ErrInvalidIssuer)
	}

	return jwt.Claims{
		UserID:   sub.(string), //nolint:forcetypeassert
		DeviceID: dev.(string), //nolint:forcetypeassert
	}, nil
}

func (p *Parser) userTokenKey(t *jwtgo.Token) (interface{}, error) {
	userTokenSigningMethod := jwtgo.SigningMethodHS256
	if t.Method.Alg() != userTokenSigningMethod.Alg() {
		return nil, fmt.Errorf("alg=%s, expect=%v: %w", t.Method.Alg(), userTokenSigningMethod, ErrUnexpectedSigningMethod)
	}
	return []byte(p.skey), nil
}

func NewGenerator(skey SecretKey, issuer Issuer) *Generator {
	return &Generator{
		skey:   skey,
		issuer: issuer,
	}
}

type Generator struct {
	issuer Issuer
	skey   SecretKey
}

func (g *Generator) Generate(_ context.Context, userID, deviceID string) (string, error) {
	mc := jwtgo.MapClaims{
		userTokenIssuerKey:   g.issuer,
		userTokenSubjectKey:  userID,
		userTokenExpireAtKey: userTokenExpireAt,
		userTokenDeviceIDKey: deviceID,
	}
	token := jwtgo.NewWithClaims(jwtgo.SigningMethodHS256, mc)
	signed, err := token.SignedString([]byte(g.skey))
	if err != nil {
		return "", fmt.Errorf("failed to generate jwt: %w", err)
	}
	return signed, nil
}
