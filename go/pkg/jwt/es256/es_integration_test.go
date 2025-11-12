//go:build integration

package es256

import (
	"crypto/ecdsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHTTPKeySource_Key(t *testing.T) { //nolint:tparallel
	t.Parallel()

	crts := struct {
		Certificates map[string]string `json:"certificates"`
	}{
		Certificates: map[string]string{
			testKid: testLeafCertPEM,
		},
	}
	crtBody, err := json.Marshal(&crts)
	require.NoError(t, err)

	htmlBody := []byte(`<html>
		<head>
			<title>Test</title>
		</head>
		<body>
			<h1>Test</h1>
		</body>
	</html>
	`)
	type in struct {
		ca   RootCACrtURL
		cn   CrtCommonName
		opts []KeySourceOption
	}
	pubkey, err := publicKey(testPublicKeyPEM)
	require.NoError(t, err)
	tests := []struct {
		name     string
		ts       *httptest.Server
		in       in
		kid      string
		out      *ecdsa.PublicKey
		interval time.Duration
		err      error
	}{
		{
			name: "success",
			ts:   httptest.NewServer(testCertHandler(crtBody, http.StatusOK)),
			in: in{
				ca: testCACertURL,
				cn: "dev-auth.sns",
			},
			kid: testKid,
			out: pubkey,
			err: nil,
		},
		{
			name: "success (skip invalid certificate)",
			ts: httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				crts := struct {
					Certificates map[string]string `json:"certificates"`
				}{
					Certificates: map[string]string{
						"foo":   "bar",
						testKid: testLeafCertPEM,
					},
				}
				body, _ := json.Marshal(crts)
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "max-age=3600")
				w.WriteHeader(http.StatusOK)
				w.Write(body)
			})),
			in: in{
				ca: testCACertURL,
				cn: "dev-auth.sns",
			},
			kid: testKid,
			out: pubkey,
			err: nil,
		},
		{
			name: "ignore startup error",
			ts:   httptest.NewServer(testCertHandler(htmlBody, http.StatusNotFound)),
			in: in{
				ca: testCACertURL,
				cn: "dev-auth.sns",
				opts: []KeySourceOption{
					IgnoreCertificateError(),
				},
			},
			kid: testKid,
			out: nil,
			err: nil,
		},
		{
			name: "certificate get error",
			ts:   httptest.NewServer(testCertHandler(htmlBody, http.StatusInternalServerError)),
			in: in{
				ca: testCACertURL,
				cn: "dev-auth.sns",
			},
			kid: testKid,
			out: pubkey,
			err: ErrFailedGetCertificate,
		},
		{
			name: "kid doesn't match",
			ts:   httptest.NewServer(testCertHandler(crtBody, http.StatusOK)),
			in: in{
				ca: testCACertURL,
				cn: "dev-auth.sns",
			},
			kid: "hoge",
			out: nil,
			err: nil,
		},
		{
			name: "invalid ca path",
			ts:   httptest.NewServer(testCertHandler(crtBody, http.StatusOK)),
			in: in{
				ca: "http://localhost",
				cn: "dev-auth.sns",
			},
			kid: testKid,
			out: nil,
			err: ErrFailedGetCertificate,
		},
	}

	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			defer tt.ts.Close()
			ks, _, err := NewHTTPKeySource(tt.in.ca, CrtURL(tt.ts.URL), tt.in.cn, tt.in.opts...)
			require.ErrorIs(t, err, tt.err)
			if err != nil {
				return
			}
			out := ks.Key(tt.kid)
			assert.Equal(t, tt.out, out)
			if tt.out != nil {
				assert.True(t, ks.expiresAt.After(time.Now()))
			}
		})
	}
}
