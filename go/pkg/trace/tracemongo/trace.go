package tracemongo

import (
	"context"

	"go.mongodb.org/mongo-driver/event"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

type options struct {
	tracer               trace.Tracer
	withCommandAttribute bool
}

type Option func(*options)

func newDefaultOption() *options {
	return &options{
		tracer:               trace.GetGlobalTracer(),
		withCommandAttribute: false, // disable by default
	}
}

// WithTracer sets the tracer to be used for tracing.
func WithTracer(tracer trace.Tracer) Option {
	return func(o *options) {
		o.tracer = tracer
	}
}

// WithCommandAttribute use command as span attribute
func WithCommandAttribute(enable bool) Option {
	return func(o *options) {
		o.withCommandAttribute = enable
	}
}

func NewMonitor(opts ...Option) *event.CommandMonitor {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	if !t.SupportBackend(trace.TraceBackendOtel) {
		return newNoopMonitor()
	}

	provider, ok := trace.ExtractOtelTracerProvider(t)
	if !ok {
		return newNoopMonitor()
	}

	return otelmongo.NewMonitor(
		otelmongo.WithTracerProvider(provider),
		otelmongo.WithCommandAttributeDisabled(!options.withCommandAttribute),
	)
}

func newNoopMonitor() *event.CommandMonitor {
	return &event.CommandMonitor{
		Started:   func(context.Context, *event.CommandStartedEvent) {},
		Succeeded: func(context.Context, *event.CommandSucceededEvent) {},
		Failed:    func(context.Context, *event.CommandFailedEvent) {},
	}
}
