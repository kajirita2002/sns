package jwt

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromContext(t *testing.T) {
	t.Parallel()

	type args struct {
		ctx context.Context //nolint: containedctx
	}
	tests := []struct {
		name     string
		args     args
		wantUser Claims
	}{
		{
			name: "Should returns expected",
			args: args{
				ctx: context.Background(),
			},
			wantUser: Claims{},
		},
		{
			name: "Should returns expected, with user",
			args: args{
				ctx: context.WithValue(
					context.Background(),
					udKey{},
					Claims{UserID: "hoge", DeviceID: "fuga"},
				),
			},
			wantUser: Claims{UserID: "hoge", DeviceID: "fuga"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wantUser, FromContext(tt.args.ctx))
		})
	}
}

func TestClaims_Authenticated(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   Claims
		out  bool
	}{
		{
			name: "success",
			in:   Claims{UserID: "user001", DeviceID: "device001"},
			out:  true,
		},
		{
			name: "no userID",
			in:   Claims{UserID: "", DeviceID: "device001"},
			out:  false,
		},
		{
			name: "no deviceID",
			in:   Claims{UserID: "user001", DeviceID: ""},
			out:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			out := tt.in.Authenticated()
			assert.Equal(t, tt.out, out)
		})
	}
}
