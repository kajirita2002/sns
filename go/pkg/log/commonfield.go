package log

import (
	"context"

	"go.opentelemetry.io/otel/trace"

	"github.com/kajirita2002/sns/go/pkg/requestid"
)

func commonFieldsFromContext(ctx context.Context) []Field {
	var (
		otelFields = otelTraceFieldsFromContext(ctx)
	)

	fields := make([]Field, 0, len(otelFields)+1)
	fields = append(fields, otelFields...)

	if requestID := requestid.FromContext(ctx); requestID != "" {
		fields = append(fields, String("x-request-id", requestID))
	}

	return fields
}

func otelTraceFieldsFromContext(ctx context.Context) []Field {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return nil
	}

	return []Field{
		Group("traceContext",
			String("traceId", sc.TraceID().String()),
			String("spanId", sc.SpanID().String()),
			Bool("sampled", sc.IsSampled()),
		),
	}
}
