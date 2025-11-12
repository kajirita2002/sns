package profile

import (
	"context"
	"fmt"
	"os"

	"github.com/kajirita2002/sns/go/pkg/baseconfig"
	"github.com/kajirita2002/sns/go/pkg/buildstamp"
	"github.com/kajirita2002/sns/go/pkg/configloader"
	gopkgenv "github.com/kajirita2002/sns/go/pkg/env"
	"github.com/kajirita2002/sns/go/pkg/log"
)

// NewProfiler creates a new Profiler from the specified environment variables.
//
// Configurable environment variables:
// - ABM_NAME (e.g. "abema-user")
// - ABM_ENV (e.g. "development", "staging", "production")
// - ABM_PROFILE_ENABLED (e.g. "true")
// - ABM_PROFILE_BACKEND_TYPES (e.g. "datadog")
// ABM_PROFILE_DATADOG_AGENT_HOST (e.g. host IP)
func NewProfiler(ctx context.Context, logger log.Logger) (Profiler, error) {
	var (
		serviceName = os.Getenv("ABM_NAME")
		env         = os.Getenv("ABM_ENV")
		version     = buildstamp.Version()
	)

	cfg := baseconfig.NewProfileConfig()
	err := configloader.Load(ctx, cfg, configloader.WithEnv("ABM_PROFILE_"))
	if err != nil {
		return NewNoopProfiler(), fmt.Errorf("load profile config: %w", err)
	}

	return NewProfilerFromConfig(serviceName, env, version, *cfg, logger)
}

// NewProfilerFromConfig creates a new Profiler from a baseconfig.ProfileConfig.
// We recommend using NewProfilerFromEnvs to unify the configuration.
// If you want to use this function, should use gopkg/configloader to load the config
// to ensure the validation and default values.
func NewProfilerFromConfig(service, env, version string, cfg baseconfig.ProfileConfig, logger log.Logger) (Profiler, error) {
	c := newConfig(service, version, env, cfg)
	if err := c.Validate(); err != nil {
		return NewNoopProfiler(), fmt.Errorf("invalid config: %w", err)
	}

	// Profiler is not enabled.
	if !c.Enabled {
		return NewNoopProfiler(), nil
	}

	if c.multiProfilerEnabled {
		return newMultiProfiler(*c, logger), nil
	}
	if c.datadogEnabled && gopkgenv.FromShortName(c.ShortEnv).IsPrd() {
		return newDatadogProfiler(*c, logger), nil
	}
	if c.gcpEnabled {
		return newGCPProfiler(*c, logger), nil
	}
	if c.pyroscopeEnabled {
		return newPyroscopeProfiler(*c, logger), nil
	}

	return NewNoopProfiler(), nil
}

// StopFunc is a function that stops the profiler.
type StopFunc func()

// Start starts the profiler based on the baseconfig.ProfileConfig
// specified in the environment variables.
// It returns a StopFunc that stops the profiler when called.
func Start(ctx context.Context, logger log.Logger) (StopFunc, error) {
	profiler, err := NewProfiler(ctx, logger)
	if err != nil {
		return func() {}, fmt.Errorf("new profiler: %w", err)
	}

	if err := profiler.Start(ctx); err != nil {
		return func() {}, fmt.Errorf("start profiler: %w", err)
	}

	stop := func() {
		if err := profiler.Stop(); err != nil {
			logger.Error(ctx, "profiler: failed to stop", log.Error(err))
		}
	}

	return stop, nil
}
