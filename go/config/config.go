package config

import (
	"github.com/kelseyhightower/envconfig"

	"github.com/kajirita2002/sns/go/pkg/buildstamp"
)

const prefix = "ABM_INTERACTION"

func Load(spec interface{}) error {
	return envconfig.Process(prefix, spec)
}

func Usage(spec interface{}) error {
	return envconfig.Usage(prefix, spec)
}

func Version() string {
	return buildstamp.BuildVersion()
}
