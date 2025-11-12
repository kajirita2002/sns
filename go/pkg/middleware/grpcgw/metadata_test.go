package grpcgw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kajirita2002/sns/go/pkg/log"
)

func TestMetricMetadataInjector(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		middleware func(http.Handler) http.Handler
		want       *metricMetadata
		wantOK     bool
	}{
		{
			name:       "inject middleware",
			middleware: MetricMetadataInjector(),
			want: &metricMetadata{
				pathPattern: "__unknown__",
			},
			wantOK: true,
		},
		{
			name:       "no middleware",
			middleware: func(h http.Handler) http.Handler { return h },
			want:       nil,
			wantOK:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				ctx := r.Context()
				meta, ok := metricMetadataFromContext(ctx)
				assert.Equal(t, tt.wantOK, ok)
				assert.Equal(t, tt.want, meta)
			})
			tt.middleware(handler).ServeHTTP(rec, req)
		})
	}
}

func TestPathPatternFromContext(t *testing.T) {
	t.Parallel()
	const pathPattern = "/v1/tests/{id}"
	tests := []struct {
		name string
		ctx  context.Context //nolint:containedctx
		want string
	}{
		{
			name: "no metric metadata",
			ctx:  context.Background(),
			want: "",
		},
		{
			name: "no path pattern",
			ctx:  contextWithMetricMetadata(context.Background(), newMetricMetadata()),
			want: "__unknown__",
		},
		{
			name: "with path pattern",
			ctx: contextWithMetricMetadata(context.Background(), &metricMetadata{
				pathPattern: pathPattern,
			}),
			want: pathPattern,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := PathPatternFromContext(tt.ctx, log.NewNoopLogger())
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestHandlePathPattern(t *testing.T) {
	t.Parallel()
	const pathPattern = "/v1/tests/{id}"
	tests := []struct {
		name  string
		setup func(context.Context, *metricMetadata) context.Context
		want  *metricMetadata
	}{
		{
			name:  "metric metadata is not injected",
			setup: func(ctx context.Context, _ *metricMetadata) context.Context { return ctx },
			want: &metricMetadata{
				pathPattern: "__unknown__",
			},
		},
		{
			name:  "path pattern is not injected",
			setup: contextWithMetricMetadata,
			want: &metricMetadata{
				pathPattern: "__unknown__",
			},
		},
		{
			name: "metric metadata and path pattern is injected",
			setup: func(ctx context.Context, meta *metricMetadata) context.Context {
				mux := runtime.NewServeMux()
				req := &http.Request{}
				ctx, err := runtime.AnnotateIncomingContext(ctx, mux, req, "/abema.test.TestService/Get", runtime.WithHTTPPathPattern(pathPattern))
				require.NoError(t, err)
				ctx = contextWithMetricMetadata(ctx, meta)
				return ctx
			}, want: &metricMetadata{
				pathPattern: pathPattern,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			meta := newMetricMetadata()
			ctx := tt.setup(context.Background(), meta)
			handlePathPattern(ctx, log.NewNoopLogger())
			assert.Equal(t, tt.want, meta)
		})
	}
}
