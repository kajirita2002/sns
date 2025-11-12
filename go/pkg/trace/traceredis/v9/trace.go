package traceredis

import (
	"github.com/redis/go-redis/extra/redisotel/v9"
	"github.com/redis/go-redis/v9"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

type options struct {
	tracer trace.Tracer
}

type Option func(*options)

func newDefaultOption() *options {
	return &options{
		tracer: trace.GetGlobalTracer(),
	}
}

// WithTracer sets the tracer to be used for tracing.
func WithTracer(tracer trace.Tracer) Option {
	return func(o *options) {
		o.tracer = tracer
	}
}

func InstrumentTracing(client redis.UniversalClient, opts ...Option) error {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	if !t.SupportBackend(trace.TraceBackendOtel) {
		return nil
	}

	provider, ok := trace.ExtractOtelTracerProvider(t)
	if !ok {
		return nil
	}

	if err := redisotel.InstrumentTracing(
		client,
		redisotel.WithTracerProvider(provider),
	); err != nil {
		return err
	}

	return nil
}
