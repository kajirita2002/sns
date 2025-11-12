package trace

import (
	"bufio"
	"bytes"
	"context"
	"runtime/debug"
	"strings"

	ddattr "github.com/DataDog/opentelemetry-mapping-go/pkg/otlp/attributes"
	"go.opentelemetry.io/otel/codes"
	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
)

var _ otelsdktrace.SpanProcessor = (*ddotelSpanProcessor)(nil)

// ddotelSpanProcessor is a span processor that converts the names of span attributes for Datadog
type ddotelSpanProcessor struct {
	next otelsdktrace.SpanProcessor
}

func newDDOtelSpanProcessor(
	processor otelsdktrace.SpanProcessor,
) *ddotelSpanProcessor {
	return &ddotelSpanProcessor{
		next: processor,
	}
}

// OnStart is called when a span is started.
func (d *ddotelSpanProcessor) OnStart(ctx context.Context, s otelsdktrace.ReadWriteSpan) {
	d.next.OnStart(ctx, s)
}

// OnEnd is called when a span is ended.
func (d *ddotelSpanProcessor) OnEnd(s otelsdktrace.ReadOnlySpan) {
	var errAttrsLength int
	spanStatus := s.Status()
	if spanStatus.Code == codes.Error {
		// If the status code is Error, set the error attribute to true
		errAttrsLength = 3
	}

	attrs := s.Attributes()
	newAttrs := make([]Attribute, 0, len(attrs)+errAttrsLength)

	if spanStatus.Code == codes.Error {
		// If the span status is Error, add attributes for Error Tracking
		// refs. https://docs.datadoghq.com/tracing/error_tracking/#use-span-attributes-to-track-error-spans
		//
		// NOTE: In the future, if the errcode package is standardized, this debug.Stack call should be removed.
		// Stack traces should instead be uniformly added within the errcode package using Span.
		stack := d.chopStack(debug.Stack())
		spanKind := s.SpanKind().String()
		if spanKind == "" {
			spanKind = "anonymous"
		}

		newAttrs = append(newAttrs, AttrRawString("error.type", spanKind))
		newAttrs = append(newAttrs, AttrRawString("error.message", spanStatus.Description))
		newAttrs = append(newAttrs, AttrRawString("error.stack", stack))
	}

	for _, attr := range attrs {
		// Check DataDog container mappings
		if v, ok := ddattr.ContainerMappings[string(attr.Key)]; ok {
			newAttrs = append(newAttrs, AttrRawString(v, attr.Value.AsString()))
			continue
		}

		// Add as is if the attribute name does not need to be changed
		newAttrs = append(newAttrs, attr)
	}

	// In OnEnd, it is not possible to modify the Span, but attributes
	// that have been added within the code can only be referenced in OnEnd.
	// Therefore, we use ddotelModifiedSpan, which implements the ReadOnlySpan interface,
	// to allow to modify the attributes.
	d.next.OnEnd(&ddotelModifiedSpan{s, newAttrs})
}

// Shutdown is called when the span processor is shutdown.
func (d *ddotelSpanProcessor) Shutdown(ctx context.Context) error {
	return d.next.Shutdown(ctx)
}

// ForceFlush is called when the span processor is forced to flush.
func (d *ddotelSpanProcessor) ForceFlush(ctx context.Context) error {
	return d.next.ForceFlush(ctx)
}

// chopStack takes a stack trace as a byte slice s, removes any matching frames
// and the line immediately following each match, and returns the resulting
// stack trace as a string. If no frames are removed, it returns the original trace.
func (d *ddotelSpanProcessor) chopStack(s []byte) string {
	idx := bytes.IndexByte(s, '\n')
	if idx < 0 {
		return string(s)
	}
	header := s[:idx+1]
	rest := s[idx+1:]

	targets := [][]byte{
		[]byte("github.com/kajirita2002/sns/go/pkg/trace.(*ddotelSpanProcessor).OnEnd"),
		[]byte("github.com/kajirita2002/sns/go/pkg/trace.(*otelSpanProcessor).OnEnd"),
		[]byte("go.opentelemetry.io/otel/sdk/trace.(*recordingSpan).End"),
		[]byte("cloud.google.com/go/internal/trace.EndSpan"),
	}

	var b strings.Builder
	b.Grow(len(s))
	b.Write(header)

	scanner := bufio.NewScanner(bytes.NewReader(rest))
	skipNext := false
	removed := false
	for scanner.Scan() {
		line := scanner.Bytes()

		if skipNext {
			skipNext = false
			continue
		}

		matched := false
		for _, t := range targets {
			if bytes.Contains(line, t) {
				matched = true
				skipNext = true
				removed = true
				break
			}
		}

		if !matched {
			b.Write(line)
			b.WriteByte('\n')
		}
	}
	if err := scanner.Err(); err != nil {
		return string(s)
	}

	if !removed {
		return string(s)
	}
	return b.String()
}

var _ otelsdktrace.ReadOnlySpan = (*ddotelModifiedSpan)(nil)

// ddotelModifiedSpan is a wrapper around a ReadOnlySpan that modifies the attributes.
type ddotelModifiedSpan struct {
	otelsdktrace.ReadOnlySpan
	attrs []Attribute
}

func (s *ddotelModifiedSpan) Attributes() []Attribute {
	return s.attrs
}
