package profile

import (
	"errors"

	"github.com/kajirita2002/sns/go/pkg/baseconfig"
	"github.com/kajirita2002/sns/go/pkg/env"
)

type Config struct {
	*baseconfig.ProfileConfig
	Service              string
	Version              string
	ShortEnv             string
	datadogEnabled       bool
	gcpEnabled           bool
	pyroscopeEnabled     bool
	multiProfilerEnabled bool
}

func newConfig(service, version, envName string, cfg baseconfig.ProfileConfig) *Config {
	c := &Config{
		ProfileConfig: &cfg,
		Service:       service,
		Version:       version,
		ShortEnv:      env.FromName(envName).ShortName(),
	}
	for _, t := range c.BackendTypes {
		if t == ProfileBackendDatadog {
			c.datadogEnabled = true
		}
		if t == ProfileBackendGCP {
			c.gcpEnabled = true
		}
		if t == ProfileBackendPyroscope {
			c.pyroscopeEnabled = true
		}
	}
	const multipleProfilersThreshold = 2
	if len(c.BackendTypes) >= multipleProfilersThreshold {
		c.multiProfilerEnabled = true
	}
	return c
}

func (c *Config) Validate() error {
	if c.Service == "" {
		return errors.New("service is required")
	}
	if c.Version == "" {
		return errors.New("version is required")
	}
	if c.ShortEnv == "" {
		return errors.New("shortEnv is required")
	}
	return c.ProfileConfig.Validate()
}
