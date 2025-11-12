package hs256

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kajirita2002/sns/go/pkg/jwt"
)

func TestClient_Parse(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		out  jwt.Claims
		err  error
	}{
		{
			name: "valid token",
			// {
			// 	"dev": "test_device1",
			// 	"exp": 2147483647,
			// 	"iss": "dev.abema.io/v1",
			// 	"sub": "test_user1"
			// }
			in: "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NDcsImlzcyI6ImRldi5hYmVtYS5pby92MSIsInN1YiI6InRlc3RfdXNlcjEifQ.LaWKTrfR2lhXStviwA-ZfOb1bz8coUSJL8k9ZNCKzGk", //nolint: lll
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			err: nil,
		},
		{
			name: "different signing alg",
			// {
			// 	"dev": "test_device1",
			// 	"exp": 2147483647,
			// 	"iss": "dev.abema.io/v1",
			// 	"sub": "test_user1"
			// }
			in:  "eyJhbGciOiJFUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOi05MjIzMzcyMDM1MjM4OTgyMzM1LCJpc3MiOiJhYmVtYS1hdXRoIiwic3ViIjoidGVzdF91c2VyMSJ9.VW_sdI_oT3cXTkopPY2iNYAYimxuaJ1KQHelCfoDhktj6z1FlLLLKi5o", //nolint: lll
			err: ErrParseToken,
		},
		{
			name: "invalid token",
			// {
			// 	"dev": "test_device1",
			// 	"exp": 2147483647,
			// 	"iss": "dev.abema.io/v1",
			// 	"sub": "test_user1"
			// }
			in:  "invalidtoken",
			err: ErrParseToken,
		},
		{
			name: "invalid issuer",
			// {
			// 	"dev": "test_device1",
			// 	"exp": 2147483647,
			// 	"iss": "abema.auth",
			// 	"sub": "test_user1"
			// }
			in:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJ0ZXN0X2RldmljZTEiLCJleHAiOjIxNDc0ODM2NDcsImlzcyI6ImFiZW1hLmF1dGgiLCJzdWIiOiJ0ZXN0X3VzZXIxIn0.uxT496okO3IKDLOfIQTyNzqMUAO3Z6bNi7VasWRGEuU", //nolint:lll
			err: ErrInvalidIssuer,
		},
		{
			name: "missing device",
			// {
			// 	"exp": 2147483647,
			// 	"iss": "dev.abema.io/v1",
			// 	"sub": "test_user1"
			// }
			in:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjIxNDc0ODM2NDcsImlzcyI6ImRldi5hYmVtYS5pby92MSIsInN1YiI6InRlc3RfdXNlcjEifQ.TZ_pDfYTRC613oO3qz5UeuM5v68mvZm5CVnLcqqnXes", //nolint:lll
			err: ErrInvalidClaims,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			parser := NewParser(SecretKey("test-secret-token"), "dev.abema.io/v1")
			out, err := parser.Parse(context.Background(), tt.in)
			require.ErrorIs(t, err, tt.err)
			assert.Equal(t, tt.out, out)
		})
	}
}

func TestGenerator_Generate(t *testing.T) {
	testKey := "fghAhhli07rDOMsyO6eYWjfvnogWaS3VI5fFTJdvpyw="
	t.Parallel()
	ctx := context.Background()
	type in struct {
		userID   string
		deviceID string
	}
	tests := []struct {
		name    string
		in      in
		out     string
		wantErr bool
	}{
		{
			name: "success",
			in: in{
				userID:   "uid001",
				deviceID: "dev001",
			},
			out:     "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJkZXYiOiJkZXYwMDEiLCJleHAiOjIxNDc0ODM2NDcsImlzcyI6ImRldi5hYmVtYS5pby92MSIsInN1YiI6InVpZDAwMSJ9.X3RG5jpV-lD3rOP45kp8XQJHiIn5o_phFoXBngAfNd8",
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			g := NewGenerator(SecretKey(testKey), Issuer("dev.abema.io/v1"))
			out, err := g.Generate(ctx, tt.in.userID, tt.in.deviceID)
			if (err != nil) != tt.wantErr {
				t.Errorf("Generator.Generate() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			assert.Equal(t, tt.out, out)
		})
	}
}
