package profile

import (
	"context"
	"errors"
	"runtime"

	"github.com/kajirita2002/sns/go/pkg/log"
)

type MultiProfiler struct {
	cfg       *Config
	logger    log.Logger
	profilers []Profiler
}

func newMultiProfiler(cfg Config, logger log.Logger) *MultiProfiler {
	p := &MultiProfiler{
		cfg:    &cfg,
		logger: logger.NewChildWithName("multi-profiler"),
	}
	if p.cfg.datadogEnabled {
		p.profilers = append(p.profilers, newDatadogProfiler(cfg, logger))
	}
	if p.cfg.gcpEnabled {
		p.profilers = append(p.profilers, newGCPProfiler(cfg, logger))
	}
	if p.cfg.pyroscopeEnabled {
		p.profilers = append(p.profilers, newPyroscopeProfiler(cfg, logger))
	}

	return p
}

func (p *MultiProfiler) Start(ctx context.Context) error {
	if !p.cfg.Enabled {
		p.logger.Info(ctx, "no profiler backend will be started because profiler is disabled")
		return nil
	}

	runtime.SetMutexProfileFraction(int(p.cfg.MutexProfileFraction))
	runtime.SetBlockProfileRate(int(p.cfg.BlockProfileFraction))

	errs := make([]error, 0, len(p.profilers))
	for _, p := range p.profilers {
		if err := p.Start(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (p *MultiProfiler) Stop() error {
	errs := make([]error, 0, len(p.profilers))
	for _, p := range p.profilers {
		if err := p.Stop(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

var _ Profiler = (*MultiProfiler)(nil)
