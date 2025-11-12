package trace

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	otelattribute "go.opentelemetry.io/otel/attribute"
	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestOtelSpanProcessor_UTF8Sanitization(t *testing.T) {
	t.Parallel()

	exporter := tracetest.NewInMemoryExporter()
	tp := otelsdktrace.NewTracerProvider(
		otelsdktrace.WithSpanProcessor(
			newOtelSpanProcessor(
				otelsdktrace.NewSimpleSpanProcessor(exporter),
			),
		),
	)
	defer tp.Shutdown(context.Background())

	invalid := string([]byte{0xff, 0xfe, 0xfd})
	encoded := base64.StdEncoding.EncodeToString([]byte(invalid))

	_, span := tp.Tracer("test").Start(context.Background(), "test")
	span.SetAttributes(
		AttrRawString("valid_utf8", "こんにちは"),
		AttrRawString("invalid_utf8", invalid),
		AttrInt64("count", 42),
	)
	span.End()

	spans := exporter.GetSpans()

	valid := getSpanAttributeByName(t, spans, "valid_utf8")
	assert.Equal(t, "こんにちは", valid.AsString(), "valid UTF-8 string should remain unchanged")

	encodedVal := getSpanAttributeByName(t, spans, "invalid_utf8.base64")
	assert.Equal(t, encoded, encodedVal.AsString(), "invalid UTF-8 should be base64 encoded")

	assert.False(t, spanHasAttribute(t, spans, "invalid_utf8"), "original invalid_utf8 key should not exist")

	intAttr := getSpanAttributeByName(t, spans, "sns.count")
	assert.Equal(t, int64(42), intAttr.AsInt64(), "int64 attribute should remain unchanged")
}

func spanHasAttribute(t *testing.T, spans tracetest.SpanStubs, key otelattribute.Key) bool {
	t.Helper()
	for _, s := range spans {
		for _, a := range s.Attributes {
			if a.Key == key {
				return true
			}
		}
	}
	return false
}
