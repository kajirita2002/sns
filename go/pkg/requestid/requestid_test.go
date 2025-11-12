package requestid

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromContext(t *testing.T) {
	t.Parallel()
	patterns := map[string]struct {
		ctx  context.Context //nolint:containedctx
		want string
	}{
		"Should return empty if context contains no requestId": {
			ctx:  context.Background(),
			want: "",
		},
		"Should return requestId if context contains requestId": {
			ctx: func() context.Context {
				ctx := context.Background()
				return context.WithValue(ctx, key{}, "requestId")
			}(),
			want: "requestId",
		},
		"Should return empty if context contains requestId but context value key is unexpected": {
			ctx: func() context.Context {
				ctx := context.Background()
				return context.WithValue(ctx, struct{}{}, "requestId") //nolint:staticcheck
			}(),
			want: "",
		},
	}
	for n, p := range patterns {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, p.want, FromContext(p.ctx))
		})
	}
}

func TestNewContext(t *testing.T) {
	t.Parallel()
	patterns := map[string]struct {
		ctx       context.Context //nolint:containedctx
		requestID string
		want      context.Context //nolint:containedctx
	}{
		"Should return context where contains empty requestId if requestId is empty": {
			ctx:       context.Background(),
			requestID: "",
			want: func() context.Context {
				ctx := context.Background()
				return context.WithValue(ctx, key{}, "")
			}(),
		},
		"Should return context where contains requestId": {
			ctx:       context.Background(),
			requestID: "requestId",
			want: func() context.Context {
				ctx := context.Background()
				return context.WithValue(ctx, key{}, "requestId")
			}(),
		},
	}
	for n, p := range patterns {
		t.Run(n, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, p.want, NewContext(p.ctx, p.requestID))
		})
	}
}
