package es256

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/pem"
	"math"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kajirita2002/sns/go/pkg/featureflag"
	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/jwt/featureflagid"
)

const (
	testPrivateKey PrivateKey = `-----BEGIN EC PRIVATE KEY-----
MHcCAQEEIAh5qA3rmqQQuu0vbKV/+zouz/y/Iy2pLpIcWUSyImSwoAoGCCqGSM49
AwEHoUQDQgAEYD54V/vp+54P9DXarYqx4MPcm+HKRIQzNasYSoRQHQ/6S6Ps8tpM
cT+KvIIC8W/e9k0W7Cm72M1P9jU7SLf/vg==
-----END EC PRIVATE KEY-----
`
	testPublicKey PublicKey = `-----BEGIN PUBLIC KEY-----
MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEYD54V/vp+54P9DXarYqx4MPcm+HK
RIQzNasYSoRQHQ/6S6Ps8tpMcT+KvIIC8W/e9k0W7Cm72M1P9jU7SLf/vg==
-----END PUBLIC KEY-----
`
)

func TestClient_Parse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		in              string
		issuerPrefix    IssuerPrefix
		fakeFeatureFlag featureflag.Evaluator
		out             jwt.Claims
		err             error
	}{
		{
			name: "valid token",
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "auth.sns/v2",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM3MDcsImlzcyI6ImF1dGguYWJlbWEudHYvdjIiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.0_FgjTqgOB8trVIDmbEfY3UDP34b7ytNrzoRrBl_rTcekQjbrSN8bQA7iye_-HxhWxmuruTikYO_kCj703n4kQ", //nolint: lll
			issuerPrefix: "auth.sns/",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			err: nil,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 2000000030,
			//	"iss": "abema-auth",
			//	"sub": "test_user1"
			//}
			name:         "parse error (different alg)",
			in:           "eyJhbGciOiJIUzUxMiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIwMDAwMDAwMzAsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.t3I1_RfhoMkk_E-pqjjg-DacsTEEtGqqX6po_N9CmYVYKvQjMBkHWcgZ-XQc_zX1qcTtIn8eh9HhL4aln5cx3w", //nolint: lll
			issuerPrefix: "abema-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{},
			err: ErrParseToken,
		},
		{
			name: "no key id",
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "abema-auth",
			//	"sub": "test_user1"
			//}
			in:           "eyJhbGciOiJFUzI1NiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.fLx4niFVuyYC_LMFNjgYkw5v6B4oKCDmjjG1SeSGbKpz2BL_uo7M2lvLXYhqxH613ujowQhuL21OwwNT6HJiew", //nolint: lll
			issuerPrefix: "abema-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{},
			err: ErrParseToken,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "dummy-auth",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (different issuer)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImR1bW15LWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.KgMna8OvlenzOMFRMV-K9mDWL5tBjmy7oNodYF5d7_oHKBLvs1vEoHf5uTXjTSl0PYN7qyNwPEshs313XmcrAw", //nolint: lll
			issuerPrefix: "abema-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{},
			err: ErrInvalidIssuer,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 1000000030,
			//	"iss": "abema-auth",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (expired)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjEwMDAwMDAwMzAsImlzcyI6ImF1dGguYWJlbWEudHYvdjIiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.UE8uNj2c6txkf50HYaRLZl6blax_Ri_FwgZPGh6nQtzk5SBp4pnpVxRdktBI-gyPstwIEJsbD46ZBqDESm0o7Q", //nolint: lll
			issuerPrefix: "auth.sns/",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{},
			err: ErrParseToken,
		},
		{
			//{
			//	"exp": 2147483677,
			//	"iss": "abema-auth",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (missing device)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.2s9-dUxwxaq2GlsBPTmK3wCwNlicxawGJwxz7LmnmYWbjZgkV83fZqZmWXbKxMSgmTN5jNPpk-LcP8w4p7DMqA", //nolint: lll
			issuerPrefix: "sns-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{},
			err: ErrInvalidClaims,
		},
		{
			name: "valid token (no expiry mode)",
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "auth.sns/v2",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM3MDcsImlzcyI6ImF1dGguYWJlbWEudHYvdjIiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.0_FgjTqgOB8trVIDmbEfY3UDP34b7ytNrzoRrBl_rTcekQjbrSN8bQA7iye_-HxhWxmuruTikYO_kCj703n4kQ", //nolint: lll
			issuerPrefix: "auth.sns/",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			err: nil,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 2000000030,
			//	"iss": "abema-auth",
			//	"sub": "test_user1"
			//}
			name:         "parse error (different alg) (no expiry mode)",
			in:           "eyJhbGciOiJIUzUxMiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIwMDAwMDAwMzAsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.t3I1_RfhoMkk_E-pqjjg-DacsTEEtGqqX6po_N9CmYVYKvQjMBkHWcgZ-XQc_zX1qcTtIn8eh9HhL4aln5cx3w", //nolint: lll
			issuerPrefix: "sns-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{},
			err: ErrParseToken,
		},
		{
			name: "no key id (no expiry mode)",
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "abema-auth",
			//	"sub": "test_user1"
			//}
			in:           "eyJhbGciOiJFUzI1NiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.fLx4niFVuyYC_LMFNjgYkw5v6B4oKCDmjjG1SeSGbKpz2BL_uo7M2lvLXYhqxH613ujowQhuL21OwwNT6HJiew", //nolint: lll
			issuerPrefix: "sns-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{},
			err: ErrParseToken,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 2147483677,
			//	"iss": "dummy-auth",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (different issuer) (no expiry mode)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImR1bW15LWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.KgMna8OvlenzOMFRMV-K9mDWL5tBjmy7oNodYF5d7_oHKBLvs1vEoHf5uTXjTSl0PYN7qyNwPEshs313XmcrAw", //nolint: lll
			issuerPrefix: "sns-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{},
			err: ErrInvalidIssuer,
		},
		{
			//{
			//	"dev": "test_device1",
			//	"exp": 1000000030,
			//	"iss": "auth.sns/v2",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (expired) (no expiry mode)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjEwMDAwMDAwNjAsImlzcyI6ImF1dGguYWJlbWEudHYvdjIiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.lV2ilwFFPHLk0vVuyALEIV-7ZgX7Cm4RfV6JLrBFyOMwK0kDhUmSSBMf0DGiPz0YggvG9M8xamTW9DqwY6Ro7Q", //nolint: lll
			issuerPrefix: "auth.sns/",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			err: nil,
		},
		{
			//{
			//	"exp": 2147483677,
			//	"iss": "abema-auth",
			//	"kid": "df8206e7919c43db97eb6fbc47759a27a7a0ae3972864bbfaebf3416",
			//	"sub": "test_user1"
			//}
			name:         "parse error (missing device) (no expiry mode)",
			in:           "eyJhbGciOiJFUzI1NiIsImtpZCI6ImRmODIwNmU3OTE5YzQzZGI5N2ViNmZiYzQ3NzU5YTI3YTdhMGFlMzk3Mjg2NGJiZmFlYmYzNDE2IiwidHlwIjoiSldUIn0.eyJleHAiOjIxNDc0ODM2NzcsImlzcyI6ImFiZW1hLWF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.2s9-dUxwxaq2GlsBPTmK3wCwNlicxawGJwxz7LmnmYWbjZgkV83fZqZmWXbKxMSgmTN5jNPpk-LcP8w4p7DMqA", //nolint: lll
			issuerPrefix: "sns-auth",
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{},
			err: ErrInvalidClaims,
		},
	}

	ks, err := newTestKeySource()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			parser, err := NewParser(ks, tt.issuerPrefix, tt.fakeFeatureFlag)
			require.NoError(t, err)
			out, err := parser.Parse(context.Background(), tt.in)
			require.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.out, out)
		})
	}
}

// TestClient_GenerateAndParse tests generate a token and parse it.
// Testing Generate function is difficult because generated token is different each time
func TestClient_GenerateAndParse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name            string
		in              jwt.Claims
		fakeFeatureFlag featureflag.Evaluator
		out             jwt.Claims
	}{
		{
			name: "valid",
			in: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: false,
			})),
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
		},
		{
			name: "valid (no expiry mode)",
			in: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			fakeFeatureFlag: featureflag.NewFakeEvaluator(featureflag.WithFakeBools(map[string]bool{
				featureflagid.EnableNoExpiryMode.ID: true,
			})),
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
		},
	}

	ks, err := newTestKeySource()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			generator, err := NewGenerator(
				testPrivateKey, "auth.sns/v2", 30, 30, func() time.Time { return time.Unix(math.MaxInt32, 0) },
			)
			require.NoError(t, err)
			generator.exp = func() time.Duration {
				return 30 * time.Second
			}

			out, err := generator.Generate(ctx, tt.in.UserID, tt.in.DeviceID)
			require.NoError(t, err)

			parser, err := NewParser(ks, "auth.sns/", tt.fakeFeatureFlag)
			require.NoError(t, err)

			parsed, err := parser.Parse(ctx, out)
			require.NoError(t, err)
			assert.Equal(t, tt.out, parsed)
		})
	}
}

func publicKey(p PublicKey) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(p))
	if block == nil || block.Type != "PUBLIC KEY" {
		return nil, ErrInvalidPublicKey
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pubKey, ok := parsed.(*ecdsa.PublicKey)
	if !ok {
		return nil, ErrInvalidPublicKey
	}
	return pubKey, nil
}

type testKeySource struct {
	key *ecdsa.PublicKey
}

func newTestKeySource() (*testKeySource, error) {
	pubKey, err := publicKey(testPublicKey)
	if err != nil {
		return nil, err
	}
	return &testKeySource{
		key: pubKey,
	}, nil
}

func (ks *testKeySource) Key(string) *ecdsa.PublicKey {
	return ks.key
}

func testCertHandler(body []byte, status int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "max-age=3600")
		w.WriteHeader(status)
		w.Write(body)
	})
}

func Test_jitter(t *testing.T) {
	t.Parallel()
	type args struct {
		base   time.Duration
		jitter time.Duration
	}
	tests := []struct {
		name    string
		args    args
		wantMin time.Duration
		wantMax time.Duration
	}{
		{
			name: "success",
			args: args{
				base:   3 * time.Hour,
				jitter: 1 * time.Hour,
			},
			wantMin: 3 * time.Hour,
			wantMax: 4 * time.Hour,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := jitter(tt.args.base, tt.args.jitter)
			for range 1000 {
				d := got()
				assert.GreaterOrEqual(t, d, tt.wantMin)
				assert.LessOrEqual(t, d, tt.wantMax)
			}
		})
	}
}

func Test_parsePublicKey(t *testing.T) {
	t.Parallel()

	p, _ := pem.Decode([]byte(testCACertPEM))
	caCert, err := x509.ParseCertificate(p.Bytes)
	require.NoError(t, err)
	pool := x509.NewCertPool()
	pool.AddCert(caCert)
	pubkey, err := publicKey(testPublicKeyPEM)
	require.NoError(t, err)

	tests := []struct {
		name    string
		ks      *httpKeySource
		cert    []byte
		want    *ecdsa.PublicKey
		wantErr error
	}{
		{
			name: "success",
			ks: &httpKeySource{
				cPool:      pool,
				commonName: "dev-auth.sns",
			},
			cert: []byte(testLeafCertPEM),
			want: pubkey,
		},
		{
			name: "invalid certificate",
			ks: &httpKeySource{
				cPool:      pool,
				commonName: "dev-auth.sns",
			},
			cert:    []byte("bar"),
			wantErr: ErrInvalidCertificate,
		},
		{
			name: "invalid common name",
			ks: &httpKeySource{
				cPool:      pool,
				commonName: "dummy-auth.sns.io",
			},
			cert:    []byte(testLeafCertPEM),
			wantErr: ErrInvalidPublicKey,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.ks.parsePublicKey(tt.cert)
			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
		})
	}
}
