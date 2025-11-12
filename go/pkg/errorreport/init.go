package errorreport

import (
	"context"
	"fmt"
	"os"

	"github.com/kajirita2002/sns/go/pkg/buildstamp"
	"github.com/kajirita2002/sns/go/pkg/configloader"
	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/protogo/baseconfig"
)

// NewReporter creates a new Reporter from the specified environment variables.
//
// Configurable environment variables:
// - ABM_NAME (e.g. "sns-post")
// - ABM_ENV (e.g. "development", "staging", "production")
// - ABM_ERROR_REPORT_ENABLED (e.g. "true")
// - ABM_ERROR_REPORT_BACKEND_TYPES (e.g. "bugsnag")
// - ABM_ERROR_REPORT_BUGSNAG_API_KEY
func NewReporter(ctx context.Context, logger log.Logger) (Reporter, error) {
	var (
		serviceName = os.Getenv("ABM_NAME")
		env         = os.Getenv("ABM_ENV")
		version     = buildstamp.Version()
	)

	cfg := baseconfig.NewErrorReportConfig()
	err := configloader.Load(ctx, cfg, configloader.WithEnv("ABM_ERROR_REPORT_"))
	if err != nil {
		return NewNoopReporter(), fmt.Errorf("load error report config: %w", err)
	}

	return NewReporterFromConfig(ctx, serviceName, env, version, *cfg, logger)
}

// NewReporterFromConfig creates a new Reporter from a baseconfig.ErrorReportConfig.
// We recommend using NewReporterFromEnvs to unify the configuration.
// If you want to use this function, should use gopkg/configloader to load the config
// to ensure the validation and default values.
func NewReporterFromConfig(ctx context.Context, service, env, version string, cfg baseconfig.ErrorReportConfig, logger log.Logger) (Reporter, error) {
	c := newConfig(service, version, env, cfg)
	if err := c.Validate(); err != nil {
		return NewNoopReporter(), fmt.Errorf("invalid config: %w", err)
	}

	// Error report is not enabled.
	if !cfg.Enabled {
		return NewNoopReporter(), nil
	}

	return newMultiReporter(ctx, *c, logger), nil
}
