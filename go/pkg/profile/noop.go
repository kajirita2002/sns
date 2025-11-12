package profile

import "context"

type NoopProfiler struct{}

func NewNoopProfiler() *NoopProfiler {
	return &NoopProfiler{}
}

func (p *NoopProfiler) Start(_ context.Context) error {
	return nil
}

func (p *NoopProfiler) Stop() error {
	return nil
}

var _ Profiler = (*NoopProfiler)(nil)
