package report

import (
	"context"

	"github.com/bugsnag/bugsnag-go/v2"

	"github.com/kajirita2002/sns/go/pkg/buildstamp"
	"github.com/kajirita2002/sns/go/pkg/config"
	"github.com/kajirita2002/sns/go/pkg/log"
)

// NewConfiguration returns a new Configuration.
func NewConfiguration(
	bugsnagAPIKey string,
	env config.Environment,
	logger log.Logger,
) *bugsnag.Configuration {
	return &bugsnag.Configuration{
		APIKey:          bugsnagAPIKey,
		ReleaseStage:    env.String(),
		AppVersion:      buildstamp.Version(),
		ProjectPackages: []string{"main", "github.com/kajirita2002/sns/**"},
		PanicHandler:    func() {},
		Logger:          log.NewStdLogger(context.Background(), logger.NewChildWithFields(log.String("role", "bugsnag")), log.LevelInfo),
	}
}
