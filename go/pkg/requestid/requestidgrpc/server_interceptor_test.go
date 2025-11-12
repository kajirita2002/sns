package requestidgrpc

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/kajirita2002/sns/go/pkg/requestid"
)

func TestUnaryServerInterceptor(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc    string
		g       requestIDGenerator
		ctx     context.Context //nolint:containedctx
		handler grpc.UnaryHandler
	}{
		{
			desc: "missing request ID from the gRPC metadata",
			g:    &fakeRequestIDGenerator{id: "fake-request-id"},
			ctx:  context.Background(),
			handler: func(ctx context.Context, _ any) (any, error) {
				id := requestid.FromContext(ctx)

				expected := "fake-request-id"
				if id != expected {
					return nil, fmt.Errorf("unexpected request ID: %q, expected: %q", id, expected)
				}

				return nil, nil //nolint:nilnil
			},
		},
		{
			desc: "request ID is set in the gRPC metadata",
			g:    &fakeRequestIDGenerator{id: "fake-request-id"},
			ctx:  metadata.NewIncomingContext(context.Background(), metadata.Pairs("x-request-id", "previous-configured-request-id")),
			handler: func(ctx context.Context, _ any) (any, error) {
				id := requestid.FromContext(ctx)

				expected := "previous-configured-request-id"
				if id != expected {
					return nil, fmt.Errorf("unexpected request ID: %q, expected: %q", id, expected)
				}

				return nil, nil //nolint:nilnil
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			interceptor := UnaryServerInterceptor(tc.g)
			_, err := interceptor(tc.ctx, nil, nil, tc.handler)
			assert.NoError(t, err, tc.desc)
		})
	}
}
