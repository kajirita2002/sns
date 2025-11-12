package tracegrpc

import (
	"context"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	otelfilters "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc/filters"
	"google.golang.org/grpc/stats"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

// ServerStatsHandler returns a server option that traces gRPC requests.
func ServerStatsHandler(opts ...Option) stats.Handler {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	if !t.SupportBackend(trace.TraceBackendOtel) {
		return noopStatsHandler{}
	}

	provider, ok := trace.ExtractOtelTracerProvider(t)
	if !ok {
		return noopStatsHandler{}
	}

	grpcOpts := []otelgrpc.Option{
		otelgrpc.WithFilter(
			otelfilters.Not(otelfilters.HealthCheck()), // Ignore health check requests.
		),
		otelgrpc.WithTracerProvider(provider),
	}

	return otelgrpc.NewServerHandler(grpcOpts...)
}

type noopStatsHandler struct{}

func (noopStatsHandler) TagRPC(ctx context.Context, _ *stats.RPCTagInfo) context.Context {
	return ctx
}

func (noopStatsHandler) HandleRPC(_ context.Context, _ stats.RPCStats) {}

func (noopStatsHandler) TagConn(ctx context.Context, _ *stats.ConnTagInfo) context.Context {
	return ctx
}

func (noopStatsHandler) HandleConn(_ context.Context, _ stats.ConnStats) {}
