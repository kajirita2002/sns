package configloader

import (
	"os"

	"github.com/kajirita2002/sns/go/pkg/env"
)

// Load service name config from env variable.
func ServiceNameFromEnvVar() string {
	if n := os.Getenv("ABM_NAME"); n != "" {
		return n
	}

	// TODO: Remove support this after migrate configuration.
	return os.Getenv("ABM_SERVICE_NAME")
}

// Load environment config from env variable.
func EnvironmentFromEnvVar() env.Environment {
	e := os.Getenv("ABM_ENV")
	if e == "" {
		return env.EnvironmentLocal
	}
	return env.Environment(e)
}

// Load bugsnag api key config from env variable.
// TODO: Remove this after migrate to use gopkg/errorreport.
func BugSnagAPIKeyFromEnvVar() string {
	// Support https://github.com/kajirita2002/sns/protogotree/main/gopkg/errorreport.
	if k := os.Getenv("ABM_ERROR_REPORT_BUGSNAG_API_KEY"); k != "" {
		return k
	}

	// TODO: Remove support this after migrate configuration to use gopkg/errorreport.
	return os.Getenv("ABM_BUGSNAG_API_KEY")
}

// Load mine id config from env variable.
func MineIDFromEnvVar() string {
	return os.Getenv("ABM_MINE_ID")
}
