package tracegrpc

import (
	"context"
	"errors"
	"testing"

	otelcodes "go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/stats"
	grpcstatus "google.golang.org/grpc/status"
)

func TestCustomStatusClientHandler_HandleRPC(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name           string
		rpcStats       stats.RPCStats
		nonErrorCodes  map[codes.Code]struct{}
		expectedStatus otelcodes.Code
		spanRecording  bool
	}{
		{
			name:           "non-End stats should not process",
			rpcStats:       &stats.Begin{},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Unset,
			spanRecording:  true,
		},
		{
			name:           "End with no error should not process",
			rpcStats:       &stats.End{Error: nil},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Unset,
			spanRecording:  true,
		},
		{
			name:           "End with non-gRPC error should not process",
			rpcStats:       &stats.End{Error: errors.New("non-grpc error")},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Unset,
			spanRecording:  true,
		},
		{
			name:           "gRPC error not in nonErrorCodes should not override",
			rpcStats:       &stats.End{Error: grpcstatus.Error(codes.Internal, "internal error")},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Unset,
			spanRecording:  true,
		},
		{
			name:           "gRPC error in nonErrorCodes should override when span is recording",
			rpcStats:       &stats.End{Error: grpcstatus.Error(codes.NotFound, "not found")},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Ok,
			spanRecording:  true,
		},
		{
			name:           "gRPC error in nonErrorCodes should not override when span is not recording",
			rpcStats:       &stats.End{Error: grpcstatus.Error(codes.NotFound, "not found")},
			nonErrorCodes:  map[codes.Code]struct{}{codes.NotFound: {}},
			expectedStatus: otelcodes.Unset,
			spanRecording:  false,
		},
		{
			name:           "gRPC NotFound error not in nonErrorCodes should not be overridden",
			rpcStats:       &stats.End{Error: grpcstatus.Error(codes.NotFound, "not found")},
			nonErrorCodes:  map[codes.Code]struct{}{},
			expectedStatus: otelcodes.Unset,
			spanRecording:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exporter := tracetest.NewInMemoryExporter()
			tp := trace.NewTracerProvider(
				trace.WithSyncer(exporter),
			)
			tracer := tp.Tracer("test")

			ctx, span := tracer.Start(context.Background(), "test-span")
			if !tt.spanRecording {
				span.End() // End the span to make IsRecording() return false
			}

			mockBaseHandler := &mockStatsHandler{}

			handler := &customStatusClientHandler{
				baseHandler:   mockBaseHandler,
				nonErrorCodes: tt.nonErrorCodes,
			}

			handler.HandleRPC(ctx, tt.rpcStats)

			if !mockBaseHandler.handleRPCCalled {
				t.Error("Expected base handler HandleRPC to be called")
			}

			if tt.spanRecording {
				span.End()
			}

			spans := exporter.GetSpans()
			if len(spans) == 0 {
				t.Fatal("Expected at least one span")
			}

			span0 := spans[0]
			if span0.Status.Code != tt.expectedStatus {
				t.Errorf("Expected span status to be %v, got %v", tt.expectedStatus, span0.Status.Code)
			}
		})
	}
}

type mockStatsHandler struct {
	handleRPCCalled bool
}

func (m *mockStatsHandler) TagRPC(ctx context.Context, _ *stats.RPCTagInfo) context.Context {
	return ctx
}

func (m *mockStatsHandler) HandleRPC(_ context.Context, _ stats.RPCStats) {
	m.handleRPCCalled = true
}

func (m *mockStatsHandler) TagConn(ctx context.Context, _ *stats.ConnTagInfo) context.Context {
	return ctx
}

func (m *mockStatsHandler) HandleConn(_ context.Context, _ stats.ConnStats) {}
