package buildstamp

import (
	"fmt"
	"strings"
)

var (
	buildVersion    = "none" //nolint:gochecknoglobals
	buildBranch     = "none" //nolint:gochecknoglobals
	buildTimestamp  = "none" //nolint:gochecknoglobals
	buildCommitHash = "none" //nolint:gochecknoglobals
	buildRepository = "none" //nolint:gochecknoglobals
)

func Version() string {
	return extractVersion(buildVersion)
}

func BuildVersion() string {
	return buildVersion
}

func BuildBranch() string {
	return buildBranch
}

func BuildTimestamp() string {
	return buildTimestamp
}

func BuildCommitHash() string {
	return buildCommitHash
}

func BuildRepository() string {
	return buildRepository
}

func String() string {
	return fmt.Sprintf(
		"version: %s, build-version: %s, build-branch: %s, build-timestamp: %s",
		extractVersion(buildVersion),
		buildVersion,
		buildBranch,
		buildTimestamp,
	)
}

func extractVersion(bv string) string {
	c := strings.Split(bv, "/")
	return c[len(c)-1]
}
