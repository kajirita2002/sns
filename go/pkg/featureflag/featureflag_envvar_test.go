package featureflag

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_parseEnvs(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		desc   string
		envs   []string
		prefix string
		want   map[string]string
	}{
		{
			desc:   "empty",
			envs:   []string{},
			prefix: "ABM_FEATURE_FLAG_",
			want:   map[string]string{},
		},
		{
			desc: "ok",
			envs: []string{
				"ABM_FEATURE_FLAG_ENABLE_FOO=true",
				"ENABLE_BAR=false",
				"ABM_FEATURE_FLAG_ENABLE_BAZ=false",
				"ENABLE_QUX=true",
			},
			prefix: "ABM_FEATURE_FLAG_",
			want: map[string]string{
				"ENABLE_FOO": "true",
				"ENABLE_BAZ": "false",
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.desc, func(t *testing.T) {
			t.Parallel()
			got := parseEnvs(tc.envs, tc.prefix)
			assert.Equal(t, tc.want, got)
		})
	}
}
