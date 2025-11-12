package log

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// AddEvent adds an event to the span retrieved from the context.
// If no span is found in the context, this function does nothing.
// Fields can be used to add any additional attributes to the event.
// If a field with error type is included, it will be recorded as an error event.
//
//nolint:gocyclo
func addSpanEvent(ctx context.Context, msg string, fields ...Field) {
	span := trace.SpanFromContext(ctx)
	if !span.IsRecording() {
		return
	}

	// Convert fields to attributes and look for error
	attrs := make([]attribute.KeyValue, 0, len(fields))
	var recordErr error
	// TODO: Add masking logic for sensitive information, especially for string fields.
	for _, field := range fields {
		switch field.typ { //nolint:exhaustive
		case FieldTypeString:
			if strVal, ok := field.val.(string); ok {
				attrs = append(attrs, attribute.String(field.key, strVal))
			}
		case FieldTypeInt:
			if intVal, ok := field.val.(int); ok {
				attrs = append(attrs, attribute.Int(field.key, intVal))
			}
		case FieldTypeInt64:
			if int64Val, ok := field.val.(int64); ok {
				attrs = append(attrs, attribute.Int64(field.key, int64Val))
			}
		case FieldTypeFloat64:
			if floatVal, ok := field.val.(float64); ok {
				attrs = append(attrs, attribute.Float64(field.key, floatVal))
			}
		case FieldTypeBool:
			if boolVal, ok := field.val.(bool); ok {
				attrs = append(attrs, attribute.Bool(field.key, boolVal))
			}
		case FieldTypeError:
			if e, ok := field.val.(error); ok {
				if field.key == "error" {
					recordErr = e
				} else {
					attrs = append(attrs, attribute.String(field.key, e.Error()))
				}
			}
		}
	}

	// Add event
	if recordErr != nil {
		span.RecordError(recordErr, trace.WithAttributes(attrs...), trace.WithStackTrace(true))
	} else {
		span.AddEvent(msg, trace.WithAttributes(attrs...))
	}
}
