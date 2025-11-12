package trace

import (
	"context"
	"encoding/base64"
	"unicode/utf8"

	otelattribute "go.opentelemetry.io/otel/attribute"
	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var _ otelsdktrace.SpanProcessor = (*otelSpanProcessor)(nil)

// otelSpanProcessor is a span processor that performs processing for OTLP,
// including UTF-8 validation and conversion.
type otelSpanProcessor struct {
	next otelsdktrace.SpanProcessor
}

// newOtelSpanProcessor wraps the next processor with OTLP-specific logic,
// including UTF-8 sanitization.
func newOtelSpanProcessor(next otelsdktrace.SpanProcessor) otelsdktrace.SpanProcessor {
	return &otelSpanProcessor{
		next: next,
	}
}

func (p *otelSpanProcessor) OnStart(ctx context.Context, s otelsdktrace.ReadWriteSpan) {
	p.next.OnStart(ctx, s)
}

func (p *otelSpanProcessor) OnEnd(s otelsdktrace.ReadOnlySpan) {
	attrs := s.Attributes()
	newAttrs := make([]Attribute, 0, len(attrs))

	for _, attr := range attrs {
		if attr.Value.Type() == otelattribute.STRING {
			val := attr.Value.AsString()
			if !utf8.ValidString(val) {
				encoded := base64.StdEncoding.EncodeToString([]byte(val))
				newAttrs = append(newAttrs,
					AttrRawString(string(attr.Key)+".base64", encoded),
				)
				continue
			}
		}
		newAttrs = append(newAttrs, attr)
	}

	p.next.OnEnd(&otelModifiedSpan{
		ReadOnlySpan: s,
		attrs:        newAttrs,
	})
}

func (p *otelSpanProcessor) Shutdown(ctx context.Context) error {
	return p.next.Shutdown(ctx)
}

func (p *otelSpanProcessor) ForceFlush(ctx context.Context) error {
	return p.next.ForceFlush(ctx)
}

var _ otelsdktrace.ReadOnlySpan = (*otelModifiedSpan)(nil)

// otelModifiedSpan is a wrapper around ReadOnlySpan that overrides attributes.
type otelModifiedSpan struct {
	otelsdktrace.ReadOnlySpan
	attrs []Attribute
}

func (s *otelModifiedSpan) Attributes() []otelattribute.KeyValue {
	return s.attrs
}
