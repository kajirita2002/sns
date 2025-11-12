package grpcgw

import (
	"context"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/metadata"

	"github.com/kajirita2002/sns/go/pkg/log"
)

type (
	metricMetadataKey struct{}
	metricMetadata    struct {
		pathPattern string
	}
)

func newMetricMetadata() *metricMetadata {
	return &metricMetadata{
		pathPattern: "__unknown__",
	}
}

func (m *metricMetadata) setPathPattern(pattern string) {
	m.pathPattern = pattern
}

func contextWithMetricMetadata(ctx context.Context, meta *metricMetadata) context.Context {
	return context.WithValue(ctx, metricMetadataKey{}, meta)
}

func metricMetadataFromContext(ctx context.Context) (*metricMetadata, bool) {
	rt, ok := ctx.Value(metricMetadataKey{}).(*metricMetadata)
	return rt, ok
}

// PathPatternFromContext returns path pattern from context.
func PathPatternFromContext(ctx context.Context, logger log.Logger) string {
	mm, ok := metricMetadataFromContext(ctx)
	if !ok {
		logger.Error(ctx, "grpcgw: failed to get metadata, probably because MetricMetadataInjector is not called")
		return ""
	}
	return mm.pathPattern
}

// MetricMetadataInjector injects metric metadata to get path pattern in grpc-gateway.
func MetricMetadataInjector() func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			meta := newMetricMetadata()
			ctx := contextWithMetricMetadata(r.Context(), meta)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// WithMetricMetadata injects grpc-gateway path pattern into metric metadata.
func WithMetricMetadata(logger log.Logger) runtime.ServeMuxOption {
	return runtime.WithMetadata(func(ctx context.Context, _ *http.Request) metadata.MD {
		handlePathPattern(ctx, logger)
		return nil
	})
}

func handlePathPattern(ctx context.Context, logger log.Logger) {
	meta, ok := metricMetadataFromContext(ctx)
	if !ok {
		logger.Error(ctx, "grpcgw: failed to get metadata, probably because MetricMetadataInjector is not called")
		return
	}

	pattern, ok := runtime.HTTPPathPattern(ctx)
	if !ok {
		logger.Error(ctx, "grpcgw: failed to get grpc-gateway path pattern")
		return
	}

	meta.setPathPattern(pattern)
}
