package requestidhttp

import (
	"net/http"

	"github.com/kajirita2002/sns/go/pkg/requestid"
)

type requestIDGenerator interface {
	ShortUUID() string
}

// NewMiddleware creates a new HTTP middleware
// that generates a request ID and sets it to the request context.
func NewMiddleware(g requestIDGenerator) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// TODO: This logic was copied from abema-go-kit
			// but maybe we should have check for the request in request context first
			// before generating a new one.
			// If the request ID is already set in the context, we should use it.
			ctx := requestid.NewContext(r.Context(), g.ShortUUID())
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
