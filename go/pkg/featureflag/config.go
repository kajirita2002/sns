package featureflag

import (
	"errors"

	"github.com/kajirita2002/sns/protogo/baseconfig"
)

type Config struct {
	*baseconfig.FeatureFlagConfig
	Service          string
	Version          string
	Env              string
	bucketeerEnabled bool
	envVarEnabled    bool
}

func newConfig(service, version, env string, cfg baseconfig.FeatureFlagConfig) *Config {
	const (
		backendTypeBucketeer = "bucketeer"
		backendTypeEnvVar    = "envvar"
	)

	c := &Config{
		FeatureFlagConfig: &cfg,
		Service:           service,
		Version:           version,
		Env:               env,
	}
	for _, t := range c.BackendTypes {
		if t == backendTypeBucketeer {
			c.bucketeerEnabled = true
		}
		if t == backendTypeEnvVar {
			c.envVarEnabled = true
		}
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
	if c.Env == "" {
		return errors.New("env is required")
	}
	return c.FeatureFlagConfig.Validate()
}

func (c *Config) IsMultiBackend() bool {
	return c.bucketeerEnabled && c.envVarEnabled
}
