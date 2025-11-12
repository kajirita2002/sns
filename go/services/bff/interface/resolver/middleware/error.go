package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrorPresenter handles error presentation for GraphQL responses
func ErrorPresenter(logger *slog.Logger) func(ctx context.Context, e error) *gqlerror.Error {
	return func(ctx context.Context, e error) *gqlerror.Error {
		// Start with the default error presenter
		err := graphql.DefaultErrorPresenter(ctx, e)

		// Extract request ID from context for tracing
		requestID := GetRequestID(ctx)
		if requestID != "" {
			if err.Extensions == nil {
				err.Extensions = make(map[string]interface{})
			}
			err.Extensions["requestId"] = requestID
		}

		// Handle gRPC errors
		if st, ok := status.FromError(e); ok {
			err.Message = toUserFacingMessage(st)
			if err.Extensions == nil {
				err.Extensions = make(map[string]interface{})
			}
			err.Extensions["code"] = mapGRPCCodeToGraphQLCode(st.Code())

			// Log the error with appropriate level
			logGRPCError(logger, ctx, st, requestID)
		} else {
			// For non-gRPC errors, mask internal details in production
			if !isDevelopment() {
				err.Message = "An internal error occurred"
			}

			// Log the original error
			logger.ErrorContext(ctx, "GraphQL error",
				"error", e.Error(),
				"requestId", requestID,
				"path", graphql.GetPath(ctx),
			)
		}

		return err
	}
}

// PanicRecoverer handles panic recovery
func PanicRecoverer(logger *slog.Logger) func(ctx context.Context, err interface{}) error {
	return func(ctx context.Context, err interface{}) error {
		requestID := GetRequestID(ctx)

		// Log the panic with stack trace
		logger.ErrorContext(ctx, "Panic recovered",
			"panic", fmt.Sprintf("%v", err),
			"requestId", requestID,
			"path", graphql.GetPath(ctx),
		)

		// Return a generic error to the client
		return gqlerror.Errorf("Internal server error")
	}
}

// toUserFacingMessage converts gRPC status to user-friendly message
func toUserFacingMessage(st *status.Status) string {
	switch st.Code() {
	case codes.NotFound:
		return "The requested resource was not found"
	case codes.InvalidArgument:
		return fmt.Sprintf("Invalid request: %s", st.Message())
	case codes.Unauthenticated:
		return "Authentication required"
	case codes.PermissionDenied:
		return "You don't have permission to perform this action"
	case codes.ResourceExhausted:
		return "Rate limit exceeded. Please try again later"
	case codes.Unavailable:
		return "Service temporarily unavailable. Please try again"
	case codes.DeadlineExceeded:
		return "Request timeout. Please try again"
	case codes.AlreadyExists:
		return "Resource already exists"
	case codes.FailedPrecondition:
		return fmt.Sprintf("Precondition failed: %s", st.Message())
	default:
		if isDevelopment() {
			return st.Message()
		}
		return "An error occurred while processing your request"
	}
}

// mapGRPCCodeToGraphQLCode maps gRPC status codes to GraphQL error codes
func mapGRPCCodeToGraphQLCode(code codes.Code) string {
	switch code {
	case codes.InvalidArgument:
		return "BAD_USER_INPUT"
	case codes.NotFound:
		return "NOT_FOUND"
	case codes.AlreadyExists:
		return "ALREADY_EXISTS"
	case codes.Unauthenticated:
		return "UNAUTHENTICATED"
	case codes.PermissionDenied:
		return "FORBIDDEN"
	case codes.ResourceExhausted:
		return "RATE_LIMITED"
	case codes.FailedPrecondition:
		return "PRECONDITION_FAILED"
	case codes.Aborted:
		return "ABORTED"
	case codes.OutOfRange:
		return "OUT_OF_RANGE"
	case codes.Unimplemented:
		return "UNIMPLEMENTED"
	case codes.Internal:
		return "INTERNAL_ERROR"
	case codes.Unavailable:
		return "SERVICE_UNAVAILABLE"
	case codes.DataLoss:
		return "DATA_LOSS"
	case codes.DeadlineExceeded:
		return "DEADLINE_EXCEEDED"
	default:
		return "INTERNAL_ERROR"
	}
}

// logGRPCError logs gRPC errors with appropriate level
func logGRPCError(logger *slog.Logger, ctx context.Context, st *status.Status, requestID string) {
	attrs := []slog.Attr{
		slog.String("grpc_code", st.Code().String()),
		slog.String("grpc_message", st.Message()),
		slog.String("requestId", requestID),
		slog.Any("path", graphql.GetPath(ctx)),
	}

	// Add details if present
	if details := st.Details(); len(details) > 0 {
		attrs = append(attrs, slog.Any("grpc_details", details))
	}

	// Log with appropriate level based on code
	switch st.Code() {
	case codes.NotFound, codes.InvalidArgument, codes.AlreadyExists:
		logger.InfoContext(ctx, "gRPC client error", attrs...)
	case codes.Unauthenticated, codes.PermissionDenied:
		logger.WarnContext(ctx, "gRPC auth error", attrs...)
	case codes.ResourceExhausted:
		logger.WarnContext(ctx, "gRPC rate limit", attrs...)
	default:
		logger.ErrorContext(ctx, "gRPC error", attrs...)
	}
}

// isDevelopment checks if running in development mode
func isDevelopment() bool {
	// This should be configured from environment
	// For now, return false to always mask errors in production style
	return false
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// MultiError represents multiple errors
type MultiError struct {
	Errors []error
}

func (e MultiError) Error() string {
	if len(e.Errors) == 0 {
		return "multiple errors occurred"
	}
	return fmt.Sprintf("%d errors occurred: %v", len(e.Errors), e.Errors[0])
}

// Is checks if the error contains a specific error
func (e MultiError) Is(target error) bool {
	for _, err := range e.Errors {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

// As checks if the error can be converted to a specific type
func (e MultiError) As(target interface{}) bool {
	for _, err := range e.Errors {
		if errors.As(err, target) {
			return true
		}
	}
	return false
}
