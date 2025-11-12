package v2

import (
	"context"
	"net/http"

	"github.com/gofrs/uuid"
)

func defaultIDGenerator(context.Context) string { return uuid.Must(uuid.NewV4()).String() }

type contextIDGeneratorKey struct{}

func withLogIDContext(ctx context.Context, logID string) context.Context {
	return context.WithValue(ctx, contextIDGeneratorKey{}, logID)
}

func logIDFromContext(ctx context.Context) (string, bool) {
	logID, ok := ctx.Value(contextIDGeneratorKey{}).(string)
	return logID, ok
}

func NewContextIDGeneratorMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		logID := defaultIDGenerator(ctx)
		ctx = withLogIDContext(ctx, logID)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ContextIDGenerator(ctx context.Context) string {
	logID, ok := logIDFromContext(ctx)
	if !ok {
		return defaultIDGenerator(ctx)
	}
	return logID
}
