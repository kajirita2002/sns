package requestid

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/uid"
)

type key struct{}

// New generates a new request ID.
func New() string {
	return uid.ShortUUID()
}

// FromContext extracts the request ID from the context.
// If the request ID is not found, it returns an empty string.
func FromContext(ctx context.Context) string {
	if id := ctx.Value(key{}); id != nil {
		return id.(string) //nolint:forcetypeassert
	}

	return ""
}

// NewContext returns a new context with the request ID.
func NewContext(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, key{}, requestID)
}
