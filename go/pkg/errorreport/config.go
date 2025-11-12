package errorreport

import (
	"errors"

	"github.com/kajirita2002/sns/protogo/baseconfig"
)

type Config struct {
	*baseconfig.ErrorReportConfig
	Service        string
	Version        string
	Env            string
	BugSnagEnabled bool
}

func newConfig(service, version, env string, cfg baseconfig.ErrorReportConfig) *Config {
	c := &Config{
		ErrorReportConfig: &cfg,
		Service:           service,
		Version:           version,
		Env:               env,
	}
	for _, t := range c.BackendTypes {
		if t == ErrorReportBackendBugsnag {
			c.BugSnagEnabled = true
		}
	}
	return c
}

func (c *Config) Validate() error {
	if c.Service == "" {
		return errors.New("service is not set")
	}
	if c.Env == "" {
		return errors.New("env is not set")
	}
	if c.Version == "" {
		return errors.New("version is not set")
	}
	return c.ErrorReportConfig.Validate()
}
