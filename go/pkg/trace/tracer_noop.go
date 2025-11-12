package trace

import "context"

const (
	TraceBackendNoop = "noop"
)

type NoopTracer struct{}

func NewNoopTracer() *NoopTracer {
	return &NoopTracer{}
}

func (t *NoopTracer) ServiceName() string {
	return ""
}

func (t *NoopTracer) Backend() string {
	return TraceBackendNoop
}

func (t *NoopTracer) SupportBackend(backend string) bool {
	return backend == TraceBackendNoop
}

func (t *NoopTracer) Start(_ context.Context, _ ...StartTracerOption) error {
	return nil
}

func (t *NoopTracer) Stop() {
}

func (t *NoopTracer) StartSpan(ctx context.Context, _ string, _ ...SpanStartOption) (context.Context, Span) {
	return ctx, &noopSpan{}
}

type noopSpan struct{}

func (s *noopSpan) SetAttributes(...Attribute) {
}

func (s *noopSpan) SetName(_ string) {
}

func (s *noopSpan) AddEvent(_ string, _ ...EventOption) {
}

func (s *noopSpan) RecordError(_ error, _ ...EventOption) {
}

func (s *noopSpan) End(...SpanEndOption) {
}

func (s *noopSpan) SetError(_ error) {
}

func (s *noopSpan) SetStatus(_ SpanStatusCode, _ string) {
}
