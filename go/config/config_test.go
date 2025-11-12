package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad(t *testing.T) {
	t.Parallel()
	c := struct {
		EnableVideoClipCommand bool `default:"false" split_words:"true"`
	}{}
	require.NoError(t, Load(&c))
}

func TestUsage(t *testing.T) {
	t.Parallel()
	c := struct {
		EnableVideoClipCommand bool `default:"false" split_words:"true"`
	}{}
	require.NoError(t, Usage(&c))
}

func TestVersion(t *testing.T) {
	t.Parallel()
	require.NotEmpty(t, Version())
}

func TestEnableVideoClipCommand(t *testing.T) { //nolint:paralleltest
	tests := []struct {
		name  string
		setup func()
		want  bool
	}{
		{
			name: "default",
			want: false,
		},
		{
			name: "set",
			setup: func() {
				t.Setenv("ENABLE_VIDEO_CLIP_COMMAND", "true")
			},
			want: true,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}

			got := EnableVideoClipCommand()
			require.Equal(t, tt.want, got)
		})
	}
}
