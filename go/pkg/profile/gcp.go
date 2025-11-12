package profile

import (
	"context"
	"fmt"

	gcpprofiler "cloud.google.com/go/profiler"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const ProfileBackendGCP = "gcp"

type GCPProfiler struct {
	cfg    Config
	logger log.Logger
}

func newGCPProfiler(cfg Config, logger log.Logger) *GCPProfiler {
	return &GCPProfiler{
		cfg:    cfg,
		logger: logger.NewChildWithName("gcp-profiler"),
	}
}

func (p *GCPProfiler) Start(ctx context.Context) error {
	c := makeGCPProfileTypes(&p.cfg)
	c.Service = p.cfg.Service
	c.ServiceVersion = p.cfg.Version

	p.logger.Info(ctx, "starting gcp profiler...")
	err := gcpprofiler.Start(c)
	if err != nil {
		return fmt.Errorf("start gcp profiler: %w", err)
	}

	p.logger.Info(ctx, "gcp profiler started")
	return nil
}

func (p *GCPProfiler) Stop() error {
	return nil
}

func makeGCPProfileTypes(cfg *Config) gcpprofiler.Config {
	c := gcpprofiler.Config{
		NoCPUProfiling:       true,
		NoAllocProfiling:     true,
		NoHeapProfiling:      true,
		MutexProfiling:       false,
		NoGoroutineProfiling: true,
	}

	for _, t := range cfg.ResourceTypes {
		switch t {
		case ResourceTypeCPU:
			c.NoCPUProfiling = false
		case ResourceTypeAllocs:
			c.NoAllocProfiling = false
		case ResourceTypeHeap:
			c.NoHeapProfiling = false
		case ResourceTypeMutex:
			c.MutexProfiling = true
		case ResourceTypeGoroutine:
			c.NoGoroutineProfiling = false
		}
	}
	return c
}

var _ Profiler = (*GCPProfiler)(nil)
