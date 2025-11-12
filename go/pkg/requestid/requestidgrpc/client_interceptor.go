package requestidgrpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/kajirita2002/sns/go/pkg/requestid"
)

type requestIDGenerator interface {
	ShortUUID() string
}

// Creates a new unary client interceptor that ensures the request ID is set to the gRPC metadata.
// If the given context has a request ID, it uses it. Otherwise, it generates a new request ID.
func UnaryClientInterceptor(g requestIDGenerator) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		// Find the request ID from the context and generate a new one if not found.
		id := requestid.FromContext(ctx)
		if id == "" {
			id = g.ShortUUID()
		}

		ctx = metadata.AppendToOutgoingContext(ctx, key, id)

		return invoker(ctx, method, req, reply, cc, opts...)
	}
}
