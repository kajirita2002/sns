package v2

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewContextIDGeneratorMiddleware(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		middleware func(http.Handler) http.Handler
		want       bool
	}{
		{
			name:       "ok",
			middleware: NewContextIDGeneratorMiddleware,
			want:       true,
		},
		{
			name:       "ng",
			middleware: func(h http.Handler) http.Handler { return h },
			want:       false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				logID, ok := logIDFromContext(r.Context())
				assert.Equal(t, tt.want, ok)
				if tt.want {
					assert.NotEmpty(t, logID)
				}
			})
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			tt.middleware(handler).ServeHTTP(w, r)
		})
	}
}

func TestNewContextIDGenerator(t *testing.T) {
	t.Parallel()
	const logID = "a5c14c0e-def8-448e-a22e-0e6741443be7"
	tests := []struct {
		name string
		ctx  context.Context //nolint:containedctx
		want bool
	}{
		{
			name: "ok",
			ctx: func() context.Context {
				ctx := context.Background()
				return withLogIDContext(ctx, logID)
			}(),
			want: true,
		},
		{
			name: "ng",
			ctx:  context.Background(),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := ContextIDGenerator(tt.ctx)
			if tt.want {
				assert.Equal(t, logID, got)
			} else {
				assert.NotEmpty(t, got)
				assert.NotEqual(t, logID, got)
			}
		})
	}
}
