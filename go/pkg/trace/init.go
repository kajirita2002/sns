package trace

import (
	"context"
	"fmt"
	"os"

	"github.com/kajirita2002/sns/go/pkg/baseconfig"
	"github.com/kajirita2002/sns/go/pkg/buildstamp"
	"github.com/kajirita2002/sns/go/pkg/configloader"
	"github.com/kajirita2002/sns/go/pkg/log"
)

// NewTracerFromEnvs creates a new Tracer from the specified environment variables.
//
// Configurable environment variables:
// ABM_TRACE_ENABLED (e.g. "true")
// ABM_TRACE_BACKEND_TYPES (e.g. "otel")
// ABM_TRACE_OTEL_DDOTEL_EXPORTER_ENABLED (e.g. "true")
// ABM_TRACE_OTEL_DDOTEL_EXPORTER_DOGSTATS_HOST (e.g. host IP)
//
// service: The name of the service. (e.g. "abema-user")
// env: The environment of the service. (e.g. "development", "staging", "production")
// version: The version of the service. (e.g. "1.0.0")
func NewTracerFromEnvs(ctx context.Context, service, env, version string, logger log.Logger) (StartStopTracer, error) {
	cfg := baseconfig.NewTraceConfig()
	err := configloader.Load(ctx, cfg, configloader.WithEnv("ABM_TRACE_"))
	if err != nil {
		return NewNoopTracer(), fmt.Errorf("load trace config: %w", err)
	}

	return NewTracerFromConfig(service, env, version, *cfg, logger)
}

// Deprecated: This is a LEGACY function used for old services in abema-backend.
// It will be removed in the future.
//
// NewTracerFromConfig creates a new Tracer from a baseconfig.TraceConfig.
// We recommend using NewTracerFromEnvs to unify the configuration.
// If you want to use this function, should use gopkg/configloader to load the config
// to ensure the validation and default values.
func NewTracerFromConfig(service, env, version string, cfg baseconfig.TraceConfig, logger log.Logger) (StartStopTracer, error) {
	c := newConfig(service, version, env, cfg)
	if err := c.Validate(); err != nil {
		return NewNoopTracer(), fmt.Errorf("invalid config: %w", err)
	}

	// Tracer is not enabled.
	if !c.Enabled {
		return NewNoopTracer(), nil
	}

	var tracer StartStopTracer = NewNoopTracer()

	for _, backend := range c.BackendTypes {
		if backend == TraceBackendOtel {
			tracer = newOtelTracer(*c, logger)
			break
		}
	}

	return tracer, nil
}

// StopFunc is a function that stops the tracer.
type StopFunc func()

// Start starts the tracer and sets it as the global tracer.
// It returns a StopFunc that stops the tracer when called.
// If the tracer is not enabled, it returns nil and nil.
func Start(ctx context.Context, opts ...StartTracerOption) (Tracer, StopFunc, error) {
	var (
		serviceName = os.Getenv("ABM_NAME")
		env         = os.Getenv("ABM_ENV")
	)

	// Initialize logger.
	logger := log.New()

	// Initialize tracer.
	tracer, err := NewTracerFromEnvs(ctx, serviceName, env, buildstamp.Version(), logger)
	if err != nil {
		return NewNoopTracer(), func() {}, fmt.Errorf("new tracer: %w", err)
	}

	// Start tracer.
	// If error occurs, it will be ignored.
	if err := tracer.Start(ctx, opts...); err != nil {
		logger.Error(ctx, "Failed to start tracer. Use NoopTracer instead.", log.Error(err))
		tracer = NewNoopTracer()
	}

	// Set it as the global tracer.
	SetGlobalTracer(tracer)

	stop := func() {
		tracer.Stop()
		logger.Close()
	}

	return tracer, stop, nil
}

// Deprecated: This is a LEGACY function used for old services in abema-backend.
// It will be removed in the future.
func NewTracer(cfg Config, logger log.Logger) StartStopTracer {
	for _, backend := range cfg.BackendTypes {
		switch backend {
		case TraceBackendOtel:
			return newOtelTracer(cfg, logger)
		case TraceBackendNoop:
			return NewNoopTracer()
		}
	}

	return NewNoopTracer() // TODO
}
