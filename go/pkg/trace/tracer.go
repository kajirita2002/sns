package trace

import (
	"context"
	"sync/atomic"

	oteltrace "go.opentelemetry.io/otel/trace"
)

type Tracer interface {
	// StartSpan creates a span and a context.Context containing the newly-created span.
	//
	// If the context.Context provided in `ctx` contains a Span then the newly-created
	// Span will be a child of that span, otherwise it will be a root span. This behavior
	// can be overridden by providing `WithNewRoot()` as a SpanOption, causing the
	// newly-created Span to be a root span even if `ctx` contains a Span.
	StartSpan(ctx context.Context, spanName string, opts ...SpanStartOption) (context.Context, Span)

	// ServiceName returns the name of the service that the tracer is associated with.
	ServiceName() string

	// Returns the backend type of the tracer. E.g. "otel", "noop".
	Backend() string

	// SupportBackend returns true if the tracer supports the given backend.
	SupportBackend(backend string) bool
}

type StartTracerOption func(*startTracerOptions)

type startTracerOptions struct {
	attributes []Attribute
	commitHash string
	repository string
}

func WithServiceWideAttributes(as ...Attribute) StartTracerOption {
	return func(o *startTracerOptions) {
		o.attributes = as
	}
}

func WithCommitHash(commitHash string) StartTracerOption {
	return func(o *startTracerOptions) {
		o.commitHash = commitHash
	}
}

func WithRepository(repository string) StartTracerOption {
	return func(o *startTracerOptions) {
		o.repository = repository
	}
}

type StartStopTracer interface {
	// Start starts the tracer.
	Start(ctx context.Context, opts ...StartTracerOption) error

	// Stop stops the tracer.
	Stop()

	Tracer
}

type atomicTracer struct {
	Tracer
}

var (
	globalTracer = defaultTracerValue() //nolint:gochecknoglobals
)

func defaultTracerValue() *atomic.Value {
	v := &atomic.Value{}
	v.Store(atomicTracer{
		Tracer: NewNoopTracer(),
	})
	return v
}

func SetGlobalTracer(t Tracer) {
	globalTracer.Store(atomicTracer{Tracer: t})
}

func GetGlobalTracer() Tracer {
	t := globalTracer.Load()
	return t.(atomicTracer).Tracer //nolint:forcetypeassert
}

// StartSpan creates a span by the registered global tracer.
func StartSpan(ctx context.Context, spanName string, opts ...SpanStartOption) (context.Context, Span) {
	tracer := GetGlobalTracer()
	return tracer.StartSpan(ctx, spanName, opts...)
}

// SpanFromContext returns the span contained in the given context.
// The second return value indicates if a span was found in the context.
func SpanFromContext(ctx context.Context) (Span, bool) {
	if os := oteltrace.SpanFromContext(ctx); os.SpanContext().IsValid() {
		return &otelSpan{span: os}, true
	}

	return &noopSpan{}, false
}

// ExtractOtelTracerProvider extracts oteltrace.TracerProvider from the given tracer.
// If the given tracer is not holding oteltrace.TracerProvider, it returns false.
func ExtractOtelTracerProvider(t Tracer) (oteltrace.TracerProvider, bool) {
	switch v := t.(type) {
	case *OtelTracer:
		return v.provider, true
	default:
		return nil, false
	}
}
