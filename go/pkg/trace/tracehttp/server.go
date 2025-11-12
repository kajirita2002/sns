package tracehttp

import (
	"context"
	"net/http"

	otelhttp "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	otelfilters "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp/filters"

	"github.com/kajirita2002/sns/go/pkg/trace"
)

type wideSpanContextKey struct{}

type middlewareConfig struct {
	tracer          trace.Tracer
	ignoredPaths    []string
	ignoreMethods   []string
	routePatterner  func(ctx context.Context) string
	userIDGetter    func(ctx context.Context) string
	getShadowHeader func(r *http.Request) string
	publicEndpoint  bool
}

func newDefaultMiddlewareConfig() *middlewareConfig {
	return &middlewareConfig{
		tracer:          trace.GetGlobalTracer(),
		ignoredPaths:    []string{},
		ignoreMethods:   []string{http.MethodOptions},
		routePatterner:  func(_ context.Context) string { return "" },
		userIDGetter:    func(_ context.Context) string { return "" },
		getShadowHeader: func(_ *http.Request) string { return "" },
	}
}

type MiddlewareOption func(*middlewareConfig)

func WithIgnorePaths(paths ...string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.ignoredPaths = paths
	}
}

func WithIgnoreMethods(methods ...string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.ignoreMethods = methods
	}
}

func WithMiddlewareTracer(t trace.Tracer) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.tracer = t
	}
}

func WithRoutePatterner(f func(context.Context) string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.routePatterner = f
	}
}

func WithUserIDGetter(f func(context.Context) string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.userIDGetter = f
	}
}

func WithShadowHeaderGetter(f func(*http.Request) string) MiddlewareOption {
	return func(c *middlewareConfig) {
		c.getShadowHeader = f
	}
}

func WithPublicEndpoint() MiddlewareOption {
	return func(c *middlewareConfig) {
		c.publicEndpoint = true
	}
}

func Middleware(opts ...MiddlewareOption) func(http.Handler) http.Handler {
	cfg := newDefaultMiddlewareConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	t := cfg.tracer

	const optsLen = 4
	otelOpts := make([]otelhttp.Option, 0, optsLen)
	if t.SupportBackend(trace.TraceBackendOtel) {
		otelOpts = append(otelOpts, cfg.OtelOptions()...)
		if p, ok := trace.ExtractOtelTracerProvider(t); ok {
			otelOpts = append(otelOpts, otelhttp.WithTracerProvider(p))
		}
		otelOpts = append(otelOpts, otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}))
		if cfg.publicEndpoint {
			otelOpts = append(otelOpts, otelhttp.WithPublicEndpoint())
		}
	}

	return func(h http.Handler) http.Handler {
		// If the OpenTelemetry is enabled, wrap the client with the OpenTelemetry transport.
		if t.SupportBackend(trace.TraceBackendOtel) {
			// run order: otelhttp.NewHandler -> wideSpanHandler -> h
			h = otelhttp.NewHandler(newWideSpanHandler(h, *cfg), "", otelOpts...)
		}

		return h
	}
}

func (c *middlewareConfig) OtelOptions() []otelhttp.Option {
	opts := make([]otelhttp.Option, 0, 1)
	fs := make([]otelhttp.Filter, 0, len(c.ignoreMethods)+len(c.ignoredPaths))
	for _, method := range c.ignoreMethods {
		fs = append(fs, otelfilters.Not(otelfilters.Method(method)))
	}
	for _, path := range c.ignoredPaths {
		fs = append(fs, otelfilters.Not(otelfilters.Path(path)))
	}
	opts = append(opts, otelhttp.WithFilter(otelfilters.All(fs...)))

	return opts
}

func SetAttributesToWideSpan(ctx context.Context, attrs ...trace.Attribute) {
	span := wideSpanFromContext(ctx)
	span.SetAttributes(attrs...)
}

func newWideSpanHandler(next http.Handler, cfg middlewareConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		span, ok := trace.SpanFromContext(ctx)
		if ok {
			span.SetAttributes(
				trace.AttrRawBool("wide", true),
			)
		}

		ctx = context.WithValue(ctx, wideSpanContextKey{}, span)
		r = r.WithContext(ctx)

		// In the case of chi, the route pattern is inserted into r.Context() after next.ServeHTTP(w, r) is executed,
		// so we use defer to execute this after the handler completes.
		defer func() { //nolint:contextcheck
			if cfg.routePatterner != nil {
				if pattern := cfg.routePatterner(r.Context()); pattern != "" {
					span.SetAttributes(
						trace.AttrHTTPRoute(pattern),
					)
					span.SetName(r.Method + " " + pattern)
				}
			}

			if cfg.userIDGetter != nil {
				if userID := cfg.userIDGetter(r.Context()); userID != "" {
					span.SetAttributes(
						trace.AttrEndUserID(userID),
					)
				}
			}

			if cfg.getShadowHeader != nil {
				if tenancy := cfg.getShadowHeader(r); tenancy != "" {
					span.SetAttributes(
						trace.AttrRequestTenancy(tenancy),
					)
				}
			}

			attrs := []trace.Attribute{trace.AttrUserAgentOriginal(r.UserAgent())}
			attrs = append(attrs, trace.AttrURL(r.URL)...)

			span.SetAttributes(attrs...)
		}()

		next.ServeHTTP(w, r)
	})
}

func wideSpanFromContext(ctx context.Context) trace.Span {
	span, ok := ctx.Value(wideSpanContextKey{}).(trace.Span)
	if !ok {
		_, span = trace.NewNoopTracer().StartSpan(ctx, "noop")
	}

	return span
}
