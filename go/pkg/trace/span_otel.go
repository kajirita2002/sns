package trace

import (
	otelcodes "go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type otelSpan struct {
	span oteltrace.Span
}

func (s otelSpan) SetName(name string) {
	s.span.SetName(name)
}

func (s otelSpan) SetAttributes(as ...Attribute) {
	s.span.SetAttributes(as...)
}

func (s otelSpan) SetError(err error) {
	if err != nil {
		s.span.SetStatus(otelcodes.Error, err.Error())
	}
}

func (s otelSpan) SetStatus(code SpanStatusCode, description string) {
	otelcode := otelcodes.Unset
	switch code {
	case SpanStatusOK:
		otelcode = otelcodes.Ok
	case SpanStatusError:
		otelcode = otelcodes.Error
	case SpanStatusUnset:
		otelcode = otelcodes.Unset
	}
	s.span.SetStatus(otelcode, description)
}

func (s otelSpan) AddEvent(name string, opts ...EventOption) {
	cfg := makeEventConfig(opts...)
	var otelOpts []oteltrace.EventOption
	if len(cfg.attributes) > 0 {
		otelOpts = append(otelOpts, oteltrace.WithAttributes(cfg.attributes...))
	}
	s.span.AddEvent(name, otelOpts...)
}

func (s otelSpan) RecordError(err error, opts ...EventOption) {
	if err == nil {
		return
	}
	cfg := makeEventConfig(opts...)
	var otelOpts []oteltrace.EventOption
	if len(cfg.attributes) > 0 {
		otelOpts = append(otelOpts, oteltrace.WithAttributes(cfg.attributes...))
	}
	if cfg.stackTrace {
		otelOpts = append(otelOpts, oteltrace.WithStackTrace(true))
	}
	s.span.RecordError(err, otelOpts...)
}

func (s otelSpan) End(opts ...SpanEndOption) {
	cfg := makeSpanEndConfig(opts...)
	if cfg.err != nil {
		s.SetError(cfg.err)
	}
	s.span.End()
}
