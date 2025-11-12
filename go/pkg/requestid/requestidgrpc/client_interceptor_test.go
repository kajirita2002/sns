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

type fakeRequestIDGenerator struct {
	id string
}

func (g *fakeRequestIDGenerator) ShortUUID() string {
	return g.id
}

func TestUnaryClientInterceptor(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc    string
		g       requestIDGenerator
		ctx     context.Context //nolint:containedctx
		invoker grpc.UnaryInvoker
	}{
		{
			desc: "missing request ID from the given context",
			g:    &fakeRequestIDGenerator{id: "fake-request-id"},
			ctx:  context.Background(),
			invoker: func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
				md, ok := metadata.FromOutgoingContext(ctx)
				if !ok {
					return fmt.Errorf("missing metadata: %v, %v", md, ok)
				}

				ids := md.Get("x-request-id")
				if len(ids) == 0 {
					return fmt.Errorf("missing request ID: %v", ids)
				}

				expected := "fake-request-id"
				if ids[0] != expected {
					return fmt.Errorf("unexpected request ID: %q, expected: %q", ids[0], expected)
				}

				return nil
			},
		},
		{
			desc: "request ID is set to the given context",
			g:    &fakeRequestIDGenerator{id: "fake-request-id"},
			ctx:  requestid.NewContext(context.Background(), "previous-configured-request-id"),
			invoker: func(ctx context.Context, _ string, _, _ any, _ *grpc.ClientConn, _ ...grpc.CallOption) error {
				md, ok := metadata.FromOutgoingContext(ctx)
				if !ok {
					return fmt.Errorf("missing metadata: %v, %v", md, ok)
				}

				ids := md.Get("x-request-id")
				if len(ids) == 0 {
					return fmt.Errorf("missing request ID: %v", ids)
				}

				expected := "previous-configured-request-id"
				if ids[0] != expected {
					return fmt.Errorf("unexpected request ID: %q, expected: %q", ids[0], expected)
				}

				return nil
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()

			interceptor := UnaryClientInterceptor(tc.g)
			err := interceptor(tc.ctx, "fake-method", nil, nil, nil, tc.invoker)
			assert.NoError(t, err, tc.desc)
		})
	}
}
