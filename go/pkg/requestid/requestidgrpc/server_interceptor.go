package requestidgrpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/kajirita2002/sns/go/pkg/requestid"
)

const key = "x-request-id"

// Creates a new unary server interceptor that extract the request ID from gRPC metadata and set it to the context.
// If the request ID is not found in the metadata, it generates a new request ID.
func UnaryServerInterceptor(g requestIDGenerator) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		var id string

		if md, ok := metadata.FromIncomingContext(ctx); ok {
			ids := md.Get(key)
			if len(ids) > 0 {
				id = ids[0]
			}
		}
		if id == "" {
			id = g.ShortUUID()
		}

		ctx = requestid.NewContext(ctx, id)

		return handler(ctx, req)
	}
}
