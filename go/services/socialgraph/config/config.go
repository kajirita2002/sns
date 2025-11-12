package config

import "github.com/kelseyhightower/envconfig"

const prefix = "SNS_SOCIALGRAPH"

//nolint:gochecknoglobals
var buildVersion string

type Environment string

func Load(spec interface{}) error {
	return envconfig.Process(prefix, spec)
}

func Usage(spec interface{}) error {
	return envconfig.Usage(prefix, spec)
}

func Version() string {
	return buildVersion
}
