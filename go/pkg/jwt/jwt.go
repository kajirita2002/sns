//go:generate mockgen -destination=./mock/$GOFILE -package=mock_$GOPACKAGE -source=$GOFILE
package jwt

import (
	"context"

	"github.com/hashicorp/go-multierror"
)

type Generator interface {
	Generate(ctx context.Context, userID, deviceID string) (string, error)
}

type Parser interface {
	Parse(ctx context.Context, token string) (src Claims, err error)
}

type MultiParser struct {
	parsers []Parser
}

func NewMultiParser(ps ...Parser) *MultiParser {
	return &MultiParser{
		parsers: ps,
	}
}

func (mp *MultiParser) Parse(ctx context.Context, token string) (Claims, error) {
	var errs error
	for i := range mp.parsers {
		claims, err := mp.parsers[i].Parse(ctx, token)
		if err == nil {
			return claims, nil
		}
		errs = multierror.Append(errs, err)
	}
	return Claims{}, errs
}

type Claims struct {
	UserID   string
	DeviceID string
}

type udKey struct{}

// FromContext extracts authorized user information from context.
func FromContext(ctx context.Context) Claims {
	user := Claims{}
	if ud := ctx.Value(udKey{}); ud != nil {
		user = ud.(Claims) //nolint:forcetypeassert
	}
	return user
}

// WithUser save user data into context.
func WithUser(c context.Context, user Claims) context.Context {
	return context.WithValue(c, udKey{}, user)
}

// Authenticated tells whether this user is authenticated or not.
func (c Claims) Authenticated() bool {
	if c.UserID != "" && c.DeviceID != "" {
		return true
	}
	return false
}
