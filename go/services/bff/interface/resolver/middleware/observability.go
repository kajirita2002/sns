package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql"
	"github.com/99designs/gqlgen/graphql/handler"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// ObservabilityMiddleware provides tracing and metrics for GraphQL operations
type ObservabilityMiddleware struct {
	tracer trace.Tracer
	meter  metric.Meter
	logger *slog.Logger

	// Metrics
	requestCounter  metric.Int64Counter
	requestDuration metric.Float64Histogram
	errorCounter    metric.Int64Counter
	fieldCounter    metric.Int64Counter
	fieldDuration   metric.Float64Histogram
}

// NewObservabilityMiddleware creates a new observability middleware
func NewObservabilityMiddleware(logger *slog.Logger) (*ObservabilityMiddleware, error) {
	tracer := otel.Tracer("github.com/kajirita2002/sns/bff")
	meter := otel.Meter("github.com/kajirita2002/sns/bff")

	requestCounter, err := meter.Int64Counter(
		"graphql.requests",
		metric.WithDescription("Total number of GraphQL requests"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request counter: %w", err)
	}

	requestDuration, err := meter.Float64Histogram(
		"graphql.request.duration",
		metric.WithDescription("GraphQL request duration"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request duration histogram: %w", err)
	}

	errorCounter, err := meter.Int64Counter(
		"graphql.errors",
		metric.WithDescription("Total number of GraphQL errors"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create error counter: %w", err)
	}

	fieldCounter, err := meter.Int64Counter(
		"graphql.fields",
		metric.WithDescription("Total number of GraphQL field resolutions"),
		metric.WithUnit("1"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create field counter: %w", err)
	}

	fieldDuration, err := meter.Float64Histogram(
		"graphql.field.duration",
		metric.WithDescription("GraphQL field resolution duration"),
		metric.WithUnit("ms"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create field duration histogram: %w", err)
	}

	return &ObservabilityMiddleware{
		tracer:          tracer,
		meter:           meter,
		logger:          logger,
		requestCounter:  requestCounter,
		requestDuration: requestDuration,
		errorCounter:    errorCounter,
		fieldCounter:    fieldCounter,
		fieldDuration:   fieldDuration,
	}, nil
}

// AroundOperations traces the entire GraphQL operation
func (m *ObservabilityMiddleware) AroundOperations(h *handler.Server) {
	h.AroundOperations(func(ctx context.Context, next graphql.OperationHandler) graphql.ResponseHandler {
		oc := graphql.GetOperationContext(ctx)

		// Start span
		ctx, span := m.tracer.Start(ctx, fmt.Sprintf("GraphQL %s", oc.OperationName),
			trace.WithAttributes(
				attribute.String("graphql.operation.type", string(oc.Operation.Operation)),
				attribute.String("graphql.operation.name", oc.OperationName),
				attribute.String("request.id", GetRequestID(ctx)),
			),
		)
		defer span.End()

		// Record start time
		start := time.Now()

		// Log operation start
		m.logger.InfoContext(ctx, "GraphQL operation started",
			"operation", oc.OperationName,
			"type", string(oc.Operation.Operation),
			"requestId", GetRequestID(ctx),
			"complexity", oc.Stats.GetExtension("complexity"),
		)

		// Increment request counter
		m.requestCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("operation.type", string(oc.Operation.Operation)),
				attribute.String("operation.name", oc.OperationName),
			),
		)

		// Execute operation
		resp := next(ctx)

		return func(ctx context.Context) *graphql.Response {
			result := resp(ctx)
			duration := time.Since(start)

			// Record duration
			m.requestDuration.Record(ctx, float64(duration.Milliseconds()),
				metric.WithAttributes(
					attribute.String("operation.type", string(oc.Operation.Operation)),
					attribute.String("operation.name", oc.OperationName),
					attribute.Bool("has_errors", len(result.Errors) > 0),
				),
			)

			// Count errors
			if len(result.Errors) > 0 {
				m.errorCounter.Add(ctx, int64(len(result.Errors)),
					metric.WithAttributes(
						attribute.String("operation.type", string(oc.Operation.Operation)),
						attribute.String("operation.name", oc.OperationName),
					),
				)

				// Add errors to span
				for _, err := range result.Errors {
					span.RecordError(fmt.Errorf(err.Message))
				}
				span.SetStatus(trace.StatusCodeError, "GraphQL errors")
			}

			// Log operation completion
			m.logger.InfoContext(ctx, "GraphQL operation completed",
				"operation", oc.OperationName,
				"type", string(oc.Operation.Operation),
				"requestId", GetRequestID(ctx),
				"duration_ms", duration.Milliseconds(),
				"errors", len(result.Errors),
			)

			return result
		}
	})
}

// AroundFields traces individual field resolution
func (m *ObservabilityMiddleware) AroundFields(h *handler.Server) {
	h.AroundFields(func(ctx context.Context, next graphql.Resolver) (interface{}, error) {
		fc := graphql.GetFieldContext(ctx)

		// Skip introspection fields
		if fc.Object == "Query" && (fc.Field.Name == "__schema" || fc.Field.Name == "__type") {
			return next(ctx)
		}

		// Start span
		ctx, span := m.tracer.Start(ctx, fmt.Sprintf("%s.%s", fc.Object, fc.Field.Name),
			trace.WithAttributes(
				attribute.String("graphql.field.object", fc.Object),
				attribute.String("graphql.field.name", fc.Field.Name),
			),
		)
		defer span.End()

		// Record start time
		start := time.Now()

		// Increment field counter
		m.fieldCounter.Add(ctx, 1,
			metric.WithAttributes(
				attribute.String("object", fc.Object),
				attribute.String("field", fc.Field.Name),
			),
		)

		// Resolve field
		result, err := next(ctx)

		// Record duration
		duration := time.Since(start)
		m.fieldDuration.Record(ctx, float64(duration.Microseconds()),
			metric.WithAttributes(
				attribute.String("object", fc.Object),
				attribute.String("field", fc.Field.Name),
				attribute.Bool("error", err != nil),
			),
		)

		// Handle errors
		if err != nil {
			span.RecordError(err)
			span.SetStatus(trace.StatusCodeError, err.Error())

			// Log slow fields
			if duration > 100*time.Millisecond {
				m.logger.WarnContext(ctx, "Slow field resolution",
					"object", fc.Object,
					"field", fc.Field.Name,
					"duration_ms", duration.Milliseconds(),
					"error", err,
				)
			}
		}

		return result, err
	})
}

// LoggingMiddleware provides structured logging for GraphQL operations
func LoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			requestID := GetRequestID(r.Context())

			// Create a wrapped response writer to capture status code
			wrapped := &responseWriter{
				ResponseWriter: w,
				statusCode:     200,
			}

			// Log request
			logger.InfoContext(r.Context(), "HTTP request started",
				"method", r.Method,
				"path", r.URL.Path,
				"remote_addr", r.RemoteAddr,
				"user_agent", r.UserAgent(),
				"request_id", requestID,
			)

			// Process request
			next.ServeHTTP(wrapped, r)

			// Log response
			duration := time.Since(start)
			logger.InfoContext(r.Context(), "HTTP request completed",
				"method", r.Method,
				"path", r.URL.Path,
				"status", wrapped.statusCode,
				"duration_ms", duration.Milliseconds(),
				"bytes_written", wrapped.bytesWritten,
				"request_id", requestID,
			)
		})
	}
}

// responseWriter wraps http.ResponseWriter to capture status code and bytes written
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	bytesWritten int
	written      bool
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.written = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}
