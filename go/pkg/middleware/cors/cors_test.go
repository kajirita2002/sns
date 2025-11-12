package cors

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDomain_Match(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		origin string
		rule   Domain
		want   bool
	}{
		{
			name:   "valid origin with naked domain",
			origin: "https://sns",
			rule: Domain{
				Domain: "sns",
			},
			want: true,
		},
		{
			name:   "invalid origin with subdomain",
			origin: "https://canary.sns",
			rule: Domain{
				Domain: "sns",
			},
			want: false,
		},
		{
			name:   "valid origin with subdomain",
			origin: "https://canary.sns",
			rule: Domain{
				Domain:           "sns",
				IncludeSubdomain: true,
			},
			want: true,
		},
		{
			name:   "invalid origin with http scheme",
			origin: "http://sns",
			rule: Domain{
				Domain: "sns",
			},
			want: false,
		},
		{
			name:   "valid origin with http scheme",
			origin: "http://sns",
			rule: Domain{
				Domain:        "sns",
				AllowInsecure: true,
			},
			want: true,
		},
		{
			name:   "valid origin with multi level subdomain",
			origin: "https://release-rock.ed.c3.sns.io",
			rule: Domain{
				Domain:           "sns.io",
				IncludeSubdomain: true,
			},
			want: true,
		},
		{
			name:   "invalid origin with multi level subdomain",
			origin: "https://release-paper.ed.c3.sns.io",
			rule: Domain{
				Domain:           "xp.c3.sns.io",
				IncludeSubdomain: true,
			},
			want: false,
		},
		{
			name:   "invalid origin with incorrect domain",
			origin: "https://sns.example.com",
			rule: Domain{
				Domain:           "sns",
				IncludeSubdomain: true,
			},
			want: false,
		},
		{
			name:   "invalid origin with incorrect domain",
			origin: "https://evil-sns",
			rule: Domain{
				Domain:           "sns",
				IncludeSubdomain: true,
			},
			want: false,
		},
		{
			name:   "valid origin with naked domain with port",
			origin: "https://sns:8080",
			rule: Domain{
				Domain: "sns",
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, err := url.Parse(tt.origin)
			require.NoError(t, err)
			got := tt.rule.Match(u)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestLoopback_Match(t *testing.T) {
	t.Parallel()
	rule := Loopback{}
	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{
			name:   "valid loopback IPv4 address",
			origin: "http://127.0.0.1",
			want:   true,
		},
		{
			name:   "invalid loopback IPv4 address",
			origin: "http://192.168.0.1",
			want:   false,
		},
		{
			name:   "valid loopback IPv6 address",
			origin: "http://[::1]",
			want:   true,
		},
		{
			name:   "invalid loopback IPv6 address",
			origin: "http://[::ffff:0:192.168.0.1]",
			want:   false,
		},
		{
			name:   "valid loopback hostname",
			origin: "http://localhost",
			want:   true,
		},
		{
			name:   "valid loopback hostname with https scheme",
			origin: "https://localhost",
			want:   true,
		},
		{
			name:   "valid loopback hostname with port",
			origin: "http://localhost:8080",
			want:   true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, err := url.Parse(tt.origin)
			require.NoError(t, err)
			got := rule.Match(u)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestIsValidOrigin(t *testing.T) {
	t.Parallel()
	rules := []OriginValidationRule{
		Loopback{},
		Domain{Domain: "sns", IncludeSubdomain: true, AllowInsecure: true},
		Domain{Domain: "amds2.com", IncludeSubdomain: true},
		Domain{Domain: "sns.tv", IncludeSubdomain: true},
		Domain{Domain: "sns.github.io"},
		Domain{Domain: "contents-sns.com", IncludeSubdomain: true, AllowInsecure: true},
	}
	tests := []struct {
		name    string
		origins []string
		want    bool
	}{
		{
			name: "return false when origin is invalid",
			origins: []string{
				"http://sns.io",
				"https://fake-sns.io",
				"http://testsns.tv",
				"http://google.com:80",
				"192.168.0.1",
				"https://example.amds2.io",
				"http://sns.ioo",
				"http://sns.tv",
				"https://sns.github.io",
				"http://127.0.0.1.example.com",
				"https://127.0.0.1.example.com",
				"invalid-url",
				"",
			},
			want: false,
		},
		{
			name: "return false when origin is invalid",
			origins: []string{
				"http://sns.io",
				"http://test.sns.io",
				"http://sns.tv",
				"http://test.sns.tv",
				"https://sns.io",
				"https://test.sns.io",
				"https://sns.io",
				"https://sns.tv",
				"http://dev.sns.io",
				"https://dev.sns.io",
				"https://yo.sns.tv",
				"https://sns.github.io",
				"https://example.amds2.com",
				"https://dev001-valencia.amds2.com",
				"http://localhost",
				"http://localhost:8080",
				"http://127.0.0.1",
				"http://127.0.0.1:8080",
				"https://contents-sns.com",
				"https://dev.contents-sns.com",
				"http://dev.contents-sns.com",
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for _, origin := range tt.origins {
				got := isValidOrigin(origin, rules)
				assert.Equal(t, tt.want, got, origin)
			}
		})
	}
}

func TestWithAllowHeaders(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		headers []string
		want    Option
	}{
		{
			name:    "some headers",
			headers: []string{"X-Abema-Ppv-Ticket", "X-Custom-Header"},
			want:    allowHeaders{"X-Abema-Ppv-Ticket", "X-Custom-Header"},
		},
		{
			name:    "no canonical headers",
			headers: []string{"x-ABEMA-PPV-ticket", "x-custom-header"},
			want:    allowHeaders{"X-Abema-Ppv-Ticket", "X-Custom-Header"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := WithAllowHeaders(tt.headers)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMiddleware(t *testing.T) {
	t.Parallel()
	rules := []OriginValidationRule{
		Domain{Domain: "sns.tv", IncludeSubdomain: true},
		Domain{Domain: "ed.c3.abema.io", IncludeSubdomain: true},
	}
	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	tests := []struct {
		name       string
		method     string
		origin     string
		handler    http.Handler
		wantStatus int
		wantHeader http.Header
	}{
		{
			name:   "deny when no origin request",
			method: http.MethodOptions,
			origin: "",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusForbidden,
			wantHeader: http.Header{
				"Vary": []string{"Origin"},
			},
		},
		{
			name:   "deny when empty origin request",
			method: http.MethodOptions,
			origin: " ",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusForbidden,
			wantHeader: http.Header{
				"Vary": []string{"Origin"},
			},
		},
		{
			name:   "deny when invalid origin request",
			method: http.MethodOptions,
			origin: "https://test.xp.c3.sns.io",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusForbidden,
			wantHeader: http.Header{
				"Vary": []string{"Origin"},
			},
		},
		{
			name:   "accept when valid origin request",
			method: http.MethodOptions,
			origin: "https://sns.tv",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusNoContent,
			wantHeader: http.Header{
				"Vary":                         []string{"Origin"},
				"Access-Control-Allow-Origin":  []string{"https://sns.tv"},
				"Access-Control-Allow-Methods": []string{"GET, POST, PUT, DELETE, OPTIONS"},
				"Access-Control-Allow-Headers": []string{"Accept, Accept-Encoding, Content-Type, Authorization, If-Modified-Since, If-None-Match, X-Abema-Ppv-Ticket"},
				"Access-Control-Max-Age":       []string{"86400"},
			},
		},
		{
			name:   "accept when valid origin request with credentials",
			method: http.MethodOptions,
			origin: "https://sns.tv",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
				WithAllowCredential(),
			}...)(dummyHandler),
			wantStatus: http.StatusNoContent,
			wantHeader: http.Header{
				"Vary":                             []string{"Origin"},
				"Access-Control-Allow-Credentials": []string{"true"},
				"Access-Control-Allow-Origin":      []string{"https://sns.tv"},
				"Access-Control-Allow-Methods":     []string{"GET, POST, PUT, DELETE, OPTIONS"},
				"Access-Control-Allow-Headers":     []string{"Accept, Accept-Encoding, Content-Type, Authorization, If-Modified-Since, If-None-Match, X-Abema-Ppv-Ticket"},
				"Access-Control-Max-Age":           []string{"86400"},
			},
		},
		{
			name:   "No Access-Control-Allow-Origin header with request without origin",
			method: http.MethodGet,
			origin: "",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary": []string{"Origin"},
			},
		},
		{
			name:   "return Access-Control-Allow-Origin header with get request",
			method: http.MethodGet,
			origin: "https://release-scissors.ed.c3.sns.io",
			handler: Middleware(rules, []Option{
				WithAllowHeaders([]string{"X-Abema-PPV-Ticket"}),
			}...)(dummyHandler),
			wantStatus: http.StatusOK,
			wantHeader: http.Header{
				"Vary":                        []string{"Origin"},
				"Access-Control-Allow-Origin": []string{"https://release-scissors.ed.c3.sns.io"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(tt.method, "/", http.NoBody)
			if tt.origin != "" {
				req.Header.Set("Origin", strings.TrimSpace(tt.origin))
			}
			rec := httptest.NewRecorder()
			tt.handler.ServeHTTP(rec, req)
			assert.Equal(t, tt.wantStatus, rec.Result().StatusCode)
			assert.Equal(t, tt.wantHeader, rec.Result().Header)
		})
	}
}

func TestNewRules(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		out  []OriginValidationRule
		err  error
	}{
		{
			name: "success",
			in:   "./test.yaml",
			out: []OriginValidationRule{
				Domain{Domain: "sns", IncludeSubdomain: true, AllowInsecure: true},
				Domain{Domain: "sns.github.io", IncludeSubdomain: true, AllowInsecure: false},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out, err := NewRules(tt.in)
			require.NoError(t, err)
			assert.Equal(t, tt.out, out)
		})
	}
}
