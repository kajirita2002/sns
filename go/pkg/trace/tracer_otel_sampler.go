package trace

import (
	"fmt"
	"strings"

	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// otelCustomSampler is a custom sampler that ignores spans with specific prefixes.
type otelCustomSampler struct {
	parent                 otelsdktrace.Sampler
	ignoreSpanNamePrefixes []string
}

func newOtelCustomSampler(parent otelsdktrace.Sampler, ignores []string) *otelCustomSampler {
	return &otelCustomSampler{parent: parent, ignoreSpanNamePrefixes: ignores}
}

func (s *otelCustomSampler) ShouldSample(p otelsdktrace.SamplingParameters) otelsdktrace.SamplingResult {
	for _, ignorePrefix := range s.ignoreSpanNamePrefixes {
		if strings.HasPrefix(p.Name, ignorePrefix) {
			return otelsdktrace.SamplingResult{
				Decision:   otelsdktrace.Drop,
				Tracestate: oteltrace.SpanContextFromContext(p.ParentContext).TraceState(),
			}
		}
	}
	return s.parent.ShouldSample(p)
}

func (s *otelCustomSampler) Description() string {
	return fmt.Sprintf("CustomSampler{parent:%s}", s.parent.Description())
}

var _ otelsdktrace.Sampler = (*otelCustomSampler)(nil)
