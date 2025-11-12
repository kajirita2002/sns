package trace

import (
	"errors"

	"github.com/kajirita2002/sns/go/pkg/baseconfig"
	"github.com/kajirita2002/sns/go/pkg/env"
)

type Config struct {
	*baseconfig.TraceConfig
	Service  string
	Version  string
	ShortEnv string
}

func newConfig(service, version, envName string, cfg baseconfig.TraceConfig) *Config {
	c := &Config{
		TraceConfig: &cfg,
		Service:     service,
		Version:     version,
		ShortEnv:    env.FromName(envName).ShortName(),
	}
	return c
}

func (c *Config) Validate() error {
	if c.Service == "" {
		return errors.New("service is not set")
	}
	if c.Version == "" {
		return errors.New("version is not set")
	}
	if c.ShortEnv == "" {
		return errors.New("short env is not set")
	}
	return c.TraceConfig.Validate()
}
