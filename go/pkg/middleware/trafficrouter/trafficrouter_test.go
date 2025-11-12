package trafficrouter

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestNewHttpMiddleware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                      string
		dest                      string
		setDefaultOutgoingContext func(ctx context.Context) context.Context
		wantDest                  []string
	}{
		{
			name: "header is not exists",
			dest: "",
			setDefaultOutgoingContext: func(ctx context.Context) context.Context {
				return ctx
			},
			wantDest: []string{},
		},
		{
			name: "header is exists",
			dest: "shadow",
			setDefaultOutgoingContext: func(ctx context.Context) context.Context {
				return ctx
			},
			wantDest: []string{
				"shadow",
			},
		},
		{
			name: "context already has outgoing context",
			dest: "shadow",
			setDefaultOutgoingContext: func(ctx context.Context) context.Context {
				return metadata.NewOutgoingContext(ctx, metadata.Pairs("test", "test"))
			},
			wantDest: []string{
				"shadow",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotDest := []string{}
			fn := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				md, ok := metadata.FromOutgoingContext(r.Context())
				if ok {
					gotDest = md[strings.ToLower(ShadowHeader)]
				}
				w.WriteHeader(http.StatusOK)
			})

			req, _ := http.NewRequest(http.MethodGet, "/", nil)
			if tt.dest != "" {
				req.Header.Set(ShadowHeader, tt.dest)
			}
			ctx := context.Background()
			ctx = tt.setDefaultOutgoingContext(ctx)
			req = req.WithContext(ctx)
			rec := httptest.NewRecorder()
			NewHTTPMiddleware(fn).ServeHTTP(rec, req)

			assert.Equal(t, tt.wantDest, gotDest)
		})
	}
}

func TestNewUnaryServerInterceptor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		setupContext func() context.Context
		want         []string
	}{
		{
			name: "With header",
			setupContext: func() context.Context {
				ctx := context.Background()
				return metadata.NewIncomingContext(ctx, metadata.Pairs(ShadowHeader, "test-service"))
			},
			want: []string{"test-service"},
		},
		{
			name:         "Without header",
			setupContext: context.Background,
			want:         nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			interceptor := NewUnaryServerInterceptor()
			ctx := tt.setupContext()

			handler := func(ctx context.Context, _ interface{}) (interface{}, error) {
				md, ok := metadata.FromOutgoingContext(ctx)
				if !ok {
					assert.Nil(t, tt.want)
					return "", nil
				}
				got := md[strings.ToLower(ShadowHeader)]
				assert.Equal(t, tt.want, got)
				return "", nil
			}

			_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{}, handler)
			if err != nil {
				t.Fatalf("Interceptor returned error: %v", err)
			}
		})
	}
}

func TestGetShadowHeaderFromContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		setContext func(t *testing.T, ctx context.Context) context.Context
		want       string
	}{
		{
			name: "header is not exists",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return ctx
			},
			want: "",
		},
		{
			name: "header is exists in incoming context",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return metadata.NewIncomingContext(ctx, metadata.Pairs(strings.ToLower(ShadowHeader), "shadow"))
			},
			want: "shadow",
		},
		{
			name: "header is exists in outgoing context",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return metadata.NewOutgoingContext(ctx, metadata.Pairs(strings.ToLower(ShadowHeader), "shadow"))
			},
			want: "shadow",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			ctx = tt.setContext(t, ctx)

			assert.Equal(t, tt.want, GetShadowHeaderFromContext(ctx))
		})
	}
}

// mockTransport は http.RoundTripper インターフェースのモック実装です
type mockTransport struct {
	lastRequest *http.Request
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m.lastRequest = req
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
}

func TestTransportRoundTrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		setContext func(t *testing.T, ctx context.Context) context.Context
		want       string
	}{
		{
			name: "With service destination in incoming context",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return metadata.NewIncomingContext(ctx, metadata.Pairs(strings.ToLower(ShadowHeader), "test-service"))
			},
			want: "test-service",
		},
		{
			name: "With service destination in outgoing context",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return metadata.NewOutgoingContext(ctx, metadata.Pairs(strings.ToLower(ShadowHeader), "test-service"))
			},
			want: "test-service",
		},
		{
			name: "Without service destination",
			setContext: func(t *testing.T, ctx context.Context) context.Context {
				t.Helper()
				return ctx
			},
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockT := &mockTransport{}
			customTransport := &transport{origin: mockT}

			ctx := tt.setContext(t, context.Background())
			req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "dummy", nil)
			b, err := customTransport.RoundTrip(req)
			if err != nil {
				t.Fatalf("RoundTrip failed: %v", err)
			}
			defer b.Body.Close()

			if mockT.lastRequest.Header.Get(ShadowHeader) != tt.want {
				t.Errorf("Expected header %s to be %s, got %s",
					ShadowHeader,
					tt.want,
					mockT.lastRequest.Header.Get(ShadowHeader))
			}
		})
	}
}

func TestNewHTTPTransport(t *testing.T) {
	t.Parallel()

	mockRT := &mockTransport{}
	wrappedTransport := NewHTTPTransport(mockRT)

	customTransport, ok := wrappedTransport.(*transport)
	if !ok {
		t.Fatalf("Expected *transport, got %T", wrappedTransport)
	}

	if customTransport.origin != mockRT {
		t.Errorf("Expected origin to be the mock RoundTripper, got %T", customTransport.origin)
	}
}
