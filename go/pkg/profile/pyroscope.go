package profile

import (
	"context"
	"fmt"

	pyroscopeprofiler "github.com/grafana/pyroscope-go"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const ProfileBackendPyroscope = "pyroscope"

type PyroscopeProfiler struct {
	cfg      Config
	profiler *pyroscopeprofiler.Profiler
	logger   log.Logger
}

func newPyroscopeProfiler(cfg Config, logger log.Logger) *PyroscopeProfiler {
	return &PyroscopeProfiler{
		cfg:    cfg,
		logger: logger.NewChildWithName("pyroscope-profiler"),
	}
}

func (p *PyroscopeProfiler) Start(ctx context.Context) error {
	types := makePyroscopeProfileTypes(&p.cfg)
	pcfg := pyroscopeprofiler.Config{
		ApplicationName: p.cfg.Service,
		ServerAddress:   p.cfg.Pyroscope.Address,
		UploadRate:      p.cfg.Pyroscope.UploadRate,
		ProfileTypes:    types,
		Logger:          &pyroscopeLogger{logger: p.logger},
		Tags: map[string]string{
			"service": p.cfg.Service,
			"version": p.cfg.Version,
		},
	}

	p.logger.Info(ctx, "starting pyroscope profiler...", log.Any("config", p.cfg.Pyroscope))
	profiler, err := pyroscopeprofiler.Start(pcfg)
	if err != nil {
		return fmt.Errorf("start pyroscope profiler: %w", err)
	}

	p.logger.Info(ctx, "pyroscope profiler started")
	p.profiler = profiler
	return nil
}

func (p *PyroscopeProfiler) Stop() error {
	if p.profiler == nil {
		if err := p.profiler.Stop(); err != nil {
			return fmt.Errorf("stop pyroscope profiler: %w", err)
		}
	}
	return nil
}

func makePyroscopeProfileTypes(cfg *Config) []pyroscopeprofiler.ProfileType {
	types := make([]pyroscopeprofiler.ProfileType, 0, len(cfg.ResourceTypes))

	for _, t := range cfg.ResourceTypes {
		switch t {
		case ResourceTypeCPU:
			types = append(types, pyroscopeprofiler.ProfileCPU)
		case ResourceTypeAllocs, ResourceTypeHeap:
			types = append(types, pyroscopeprofiler.ProfileInuseObjects)
			types = append(types, pyroscopeprofiler.ProfileAllocObjects)
			types = append(types, pyroscopeprofiler.ProfileInuseSpace)
			types = append(types, pyroscopeprofiler.ProfileAllocSpace)
		case ResourceTypeGoroutine:
			types = append(types, pyroscopeprofiler.ProfileGoroutines)
		case ResourceTypeMutex:
			types = append(types, pyroscopeprofiler.ProfileMutexCount)
			types = append(types, pyroscopeprofiler.ProfileMutexDuration)
		case ResourceTypeBlock:
			types = append(types, pyroscopeprofiler.ProfileBlockCount)
			types = append(types, pyroscopeprofiler.ProfileBlockDuration)
		}
	}
	return types
}

type pyroscopeLogger struct {
	logger log.Logger
}

func (l *pyroscopeLogger) Infof(msg string, args ...interface{}) {
	l.logger.Info(context.Background(), fmt.Sprintf(msg, args...))
}

func (l *pyroscopeLogger) Debugf(msg string, args ...interface{}) {
	l.logger.Debug(context.Background(), fmt.Sprintf(msg, args...))
}

func (l *pyroscopeLogger) Errorf(msg string, args ...interface{}) {
	l.logger.Error(context.Background(), fmt.Sprintf(msg, args...))
}

var _ Profiler = (*PyroscopeProfiler)(nil)
