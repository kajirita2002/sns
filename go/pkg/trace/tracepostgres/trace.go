package tracepostgres

import (
	"context"

	"github.com/exaring/otelpgx"
	"github.com/jackc/pgx/v5"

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

func NewPgxTracer(opts ...Option) pgx.QueryTracer {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	if !t.SupportBackend(trace.TraceBackendOtel) {
		return newNoopPgxQueryTracer()
	}

	provider, ok := trace.ExtractOtelTracerProvider(t)
	if !ok {
		return newNoopPgxQueryTracer()
	}

	return otelpgx.NewTracer(
		otelpgx.WithTracerProvider(provider),
	)
}

type noopPgxQueryTracer struct{}

func newNoopPgxQueryTracer() pgx.QueryTracer {
	return &noopPgxQueryTracer{}
}

func (n *noopPgxQueryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (n *noopPgxQueryTracer) TraceQueryEnd(_ context.Context, _ *pgx.Conn, _ pgx.TraceQueryEndData) {}
