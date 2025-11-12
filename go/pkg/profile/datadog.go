package profile

import (
	"context"
	"fmt"

	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace"
	ddprofiler "gopkg.in/DataDog/dd-trace-go.v1/profiler"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const ProfileBackendDatadog = "datadog"

type DatadogProfiler struct {
	cfg    Config
	logger log.Logger
}

func newDatadogProfiler(cfg Config, logger log.Logger) *DatadogProfiler {
	return &DatadogProfiler{
		cfg:    cfg,
		logger: logger.NewChildWithName("datadog-profiler"),
	}
}

func (p *DatadogProfiler) Start(ctx context.Context) error {
	types := makeDatadogProfileTypes(&p.cfg)
	agentAddress := fmt.Sprintf("%s:%d", p.cfg.Datadog.AgentHost, p.cfg.Datadog.AgentPort)

	p.logger.Info(ctx, "starting datadog profiler...", log.Any("config", p.cfg.Datadog))
	ddtrace.UseLogger(ddtraceLogger{p.logger})
	err := ddprofiler.Start(
		ddprofiler.WithService(p.cfg.Service),
		ddprofiler.WithEnv(p.cfg.ShortEnv),
		ddprofiler.WithVersion(p.cfg.Version),
		ddprofiler.WithProfileTypes(types...),
		ddprofiler.WithAgentAddr(agentAddress),
	)
	if err != nil {
		return fmt.Errorf("start datadog profiler: %w", err)
	}

	p.logger.Info(ctx, "datadog profiler started")
	return nil
}

func (p *DatadogProfiler) Stop() error {
	ddprofiler.Stop()
	return nil
}

func makeDatadogProfileTypes(cfg *Config) []ddprofiler.ProfileType {
	types := make([]ddprofiler.ProfileType, 0, len(cfg.ResourceTypes))

	for _, t := range cfg.ResourceTypes {
		switch t {
		case ResourceTypeCPU:
			types = append(types, ddprofiler.CPUProfile)
		case ResourceTypeAllocs, ResourceTypeHeap:
			types = append(types, ddprofiler.HeapProfile)
		case ResourceTypeBlock:
			types = append(types, ddprofiler.BlockProfile)
		case ResourceTypeMutex:
			types = append(types, ddprofiler.MutexProfile)
		case ResourceTypeGoroutine:
			types = append(types, ddprofiler.GoroutineProfile)
		}
	}
	return types
}

var (
	_ Profiler       = (*DatadogProfiler)(nil)
	_ ddtrace.Logger = (*ddtraceLogger)(nil)
)

// ddtraceLogger is a logger for ddtrace.
type ddtraceLogger struct {
	log.Logger
}

func (d ddtraceLogger) Log(msg string) {
	d.Info(context.Background(), "ddtrace: "+msg)
}
