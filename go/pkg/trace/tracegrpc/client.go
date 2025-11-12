package tracegrpc

import (
	"context"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	grpccodes "google.golang.org/grpc/codes"
	"google.golang.org/grpc/stats"
	grpcstatus "google.golang.org/grpc/status"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

// customStatusClientHandler wraps a stats.Handler to customize span status.
type customStatusClientHandler struct {
	baseHandler   stats.Handler
	nonErrorCodes map[grpccodes.Code]struct{}
}

// TagRPC implements stats.Handler.
func (c *customStatusClientHandler) TagRPC(ctx context.Context, info *stats.RPCTagInfo) context.Context {
	return c.baseHandler.TagRPC(ctx, info)
}

// HandleRPC implements stats.Handler.
// It intercepts stats.End events to customize span status before the span is ended.
func (c *customStatusClientHandler) HandleRPC(ctx context.Context, rs stats.RPCStats) {
	// For End events, check if we need to customize the status
	end, isEnd := rs.(*stats.End)
	if isEnd && end.Error != nil {
		c.handleEndError(ctx, end.Error)
	}

	// Now call the base handler which will end the span for End events
	c.baseHandler.HandleRPC(ctx, rs)
}

// handleEndError processes errors from End events and updates span status if needed
func (c *customStatusClientHandler) handleEndError(ctx context.Context, err error) {
	s, ok := grpcstatus.FromError(err)
	if !ok {
		return
	}

	_, isNonError := c.nonErrorCodes[s.Code()]
	if !isNonError {
		return
	}

	span, isValid := trace.SpanFromContext(ctx)
	if !isValid {
		return
	}

	span.SetStatus(trace.SpanStatusOK, "")
}

// TagConn implements stats.Handler.
func (c *customStatusClientHandler) TagConn(ctx context.Context, info *stats.ConnTagInfo) context.Context {
	return c.baseHandler.TagConn(ctx, info)
}

// HandleConn implements stats.Handler.
func (c *customStatusClientHandler) HandleConn(ctx context.Context, cs stats.ConnStats) {
	c.baseHandler.HandleConn(ctx, cs)
}

// ClientStatsHandler returns a client dial option that traces gRPC requests with custom span status handling.
func ClientStatsHandler(opts ...Option) grpc.DialOption {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	if !t.SupportBackend(trace.TraceBackendOtel) {
		return grpc.EmptyDialOption{}
	}

	provider, ok := trace.ExtractOtelTracerProvider(t)
	if !ok {
		return grpc.EmptyDialOption{}
	}

	// Create the base otelgrpc handler.
	// Add other standard otelgrpc options here if needed (e.g., WithPropagators).
	baseOtelHandler := otelgrpc.NewClientHandler(
		otelgrpc.WithTracerProvider(provider),
	)

	// Wrap the base handler with our custom status handler.
	customHandler := &customStatusClientHandler{
		baseHandler:   baseOtelHandler,
		nonErrorCodes: options.nonErrorCodes,
	}

	return grpc.WithStatsHandler(customHandler)
}
