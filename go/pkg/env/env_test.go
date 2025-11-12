package env

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortName(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "dev", EnvironmentDev.ShortName())
	assert.Equal(t, "prd", EnvironmentPrd.ShortName())
	assert.Equal(t, "local", EnvironmentLocal.ShortName())
	assert.Equal(t, "load", EnvironmentLoad.ShortName())
	assert.Equal(t, "test", EnvironmentTest.ShortName())
}
