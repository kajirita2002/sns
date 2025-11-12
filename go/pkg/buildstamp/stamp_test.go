package buildstamp

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_extractVersion(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		bv   string
		want string
	}{
		{
			name: "none",
			bv:   "none",
			want: "none",
		},
		{
			name: "empty",
			bv:   "",
			want: "",
		},
		{
			name: "production release version",
			bv:   "service/microservice/v1.0.0",
			want: "v1.0.0",
		},
		{
			name: "development version",
			bv:   "payment/microservice/v1.0.1-773-g9d183884a1",
			want: "v1.0.1-773-g9d183884a1",
		},
		{
			name: "date and commit hash",
			bv:   "payment/microservice/v20240125.154707.bc39be3c2d",
			want: "v20240125.154707.bc39be3c2d",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := extractVersion(tt.bv)
			assert.Equal(t, tt.want, got)
		})
	}
}
