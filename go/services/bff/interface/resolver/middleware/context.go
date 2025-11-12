package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/metadata"
)

type contextKey string

const (
	requestIDKey     contextKey = "requestID"
	userIDKey        contextKey = "userID"
	authTokenKey     contextKey = "authToken"
	correlationIDKey contextKey = "correlationID"
)

// RequestIDMiddleware adds a unique request ID to the context
func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for existing request ID in headers
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// Add to context
		ctx := context.WithValue(r.Context(), requestIDKey, requestID)

		// Add to response headers
		w.Header().Set("X-Request-ID", requestID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CorrelationIDMiddleware ensures correlation ID is propagated
func CorrelationIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for correlation ID in headers
		correlationID := r.Header.Get("X-Correlation-ID")
		if correlationID == "" {
			// Use request ID as correlation ID if not provided
			if requestID := GetRequestID(r.Context()); requestID != "" {
				correlationID = requestID
			} else {
				correlationID = uuid.New().String()
			}
		}

		// Add to context
		ctx := context.WithValue(r.Context(), correlationIDKey, correlationID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// TimeoutMiddleware adds a timeout to the request context
func TimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AuthMiddleware extracts authentication information from headers
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Extract authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			ctx = context.WithValue(ctx, authTokenKey, authHeader)

			// TODO: Validate token and extract user ID
			// For now, just pass through
			// In production, you would validate the JWT/token here
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetRequestID retrieves the request ID from context
func GetRequestID(ctx context.Context) string {
	if v := ctx.Value(requestIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetCorrelationID retrieves the correlation ID from context
func GetCorrelationID(ctx context.Context) string {
	if v := ctx.Value(correlationIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetUserID retrieves the user ID from context
func GetUserID(ctx context.Context) string {
	if v := ctx.Value(userIDKey); v != nil {
		return v.(string)
	}
	return ""
}

// GetAuthToken retrieves the auth token from context
func GetAuthToken(ctx context.Context) string {
	if v := ctx.Value(authTokenKey); v != nil {
		return v.(string)
	}
	return ""
}

// WithUserID adds user ID to context
func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

// PrepareGRPCContext prepares context for gRPC calls with metadata
func PrepareGRPCContext(ctx context.Context) context.Context {
	md := metadata.New(make(map[string]string))

	// Add request ID
	if requestID := GetRequestID(ctx); requestID != "" {
		md.Set("x-request-id", requestID)
	}

	// Add correlation ID
	if correlationID := GetCorrelationID(ctx); correlationID != "" {
		md.Set("x-correlation-id", correlationID)
	}

	// Add auth token
	if authToken := GetAuthToken(ctx); authToken != "" {
		md.Set("authorization", authToken)
	}

	// Add trace context (if using OpenTelemetry)
	// This would be handled by OpenTelemetry instrumentation

	return metadata.NewOutgoingContext(ctx, md)
}

// ExtractFieldMask extracts the requested fields from GraphQL context
// This is a simplified version - in production you'd use graphql.CollectFieldsCtx
func ExtractFieldMask(ctx context.Context, paths []string) []string {
	// TODO: Implement actual field collection from GraphQL context
	// For now, return the provided paths
	return paths
}
