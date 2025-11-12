package tracehttp

import (
	"net/http"

	otelhttptrace "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

type clientOptions struct {
	tracer trace.Tracer
}

type ClientOption func(*clientOptions)

func newDefaultOption() *clientOptions {
	return &clientOptions{
		tracer: trace.GetGlobalTracer(),
	}
}

// WithTracer sets the tracer to be used for tracing.
func WithClientTracer(tracer trace.Tracer) ClientOption {
	return func(o *clientOptions) {
		o.tracer = tracer
	}
}

// WrapClient modifies the given client's transport to augment it with tracing and returns it.
func WrapClient(c *http.Client, opts ...ClientOption) *http.Client {
	options := newDefaultOption()
	for _, opt := range opts {
		opt(options)
	}
	t := options.tracer

	// If the OpenTelemetry is enabled, wrap the client with the OpenTelemetry transport.
	if t.SupportBackend(trace.TraceBackendOtel) {
		provider, ok := trace.ExtractOtelTracerProvider(t)
		if ok {
			c.Transport = otelhttptrace.NewTransport(
				c.Transport,
				otelhttptrace.WithTracerProvider(provider),
				otelhttptrace.WithSpanNameFormatter(func(_ string, r *http.Request) string {
					return r.Method + " " + r.URL.Host
				}),
			)
		}
	}

	return c
}
