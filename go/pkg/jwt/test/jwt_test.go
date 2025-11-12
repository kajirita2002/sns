package test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/jwt/es256"
	"github.com/kajirita2002/sns/go/pkg/jwt/hs256"
	mock_jwt "github.com/kajirita2002/sns/go/pkg/jwt/mock"
)

func TestClient_Parse(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name     string
		in       string
		out      jwt.Claims
		injector func(*mock_jwt.MockParser, *mock_jwt.MockParser)
		errs     []error
	}{
		{
			name: "valid parser1 signed token",
			in:   "hs256signedtoken",
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			injector: func(mp1 *mock_jwt.MockParser, _ *mock_jwt.MockParser) {
				mp1.EXPECT().Parse(ctx, "hs256signedtoken").Return(jwt.Claims{
					UserID:   "test_user1",
					DeviceID: "test_device1",
				}, nil)
			},
			errs: []error{},
		},
		{
			name: "valid parser2 signed token",
			in:   "es256signedtoken",
			out: jwt.Claims{
				UserID:   "test_user1",
				DeviceID: "test_device1",
			},
			injector: func(mp1 *mock_jwt.MockParser, mp2 *mock_jwt.MockParser) {
				mp1.EXPECT().Parse(ctx, "es256signedtoken").Return(jwt.Claims{}, fmt.Errorf("invalid issuer iss=%v: %w", "abema.io", hs256.ErrParseToken))
				mp2.EXPECT().Parse(ctx, "es256signedtoken").Return(jwt.Claims{
					UserID:   "test_user1",
					DeviceID: "test_device1",
				}, nil)
			},
			errs: []error{},
		},
		{
			name: "invalid token",
			in:   "invalidtoken",
			injector: func(mp1 *mock_jwt.MockParser, mp2 *mock_jwt.MockParser) {
				mp1.EXPECT().Parse(ctx, "invalidtoken").Return(jwt.Claims{}, fmt.Errorf("invalid issuer iss=%v: %w", "abema.io", hs256.ErrParseToken))
				mp2.EXPECT().Parse(ctx, "invalidtoken").Return(jwt.Claims{}, fmt.Errorf("invalid issuer iss=%v: %w", "abema.io", es256.ErrUnsupportedFormat))
			},
			errs: []error{hs256.ErrParseToken, es256.ErrUnsupportedFormat},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			mp1 := mock_jwt.NewMockParser(ctrl)
			mp2 := mock_jwt.NewMockParser(ctrl)
			mparser := jwt.NewMultiParser(mp1, mp2)
			tt.injector(mp1, mp2)
			out, err := mparser.Parse(ctx, tt.in)
			for _, c := range tt.errs {
				require.ErrorIs(t, err, c)
			}
			assert.Equal(t, tt.out, out)
		})
	}
}
