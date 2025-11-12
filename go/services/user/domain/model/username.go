package model

import (
	"regexp"
	"strings"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type Username string

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

func NewUsername(value string) (Username, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", errcode.NewInvalidArgument("username is required")
	}

	if len(value) < 3 || len(value) > 30 {
		return "", errcode.NewInvalidArgument("username must be between 3 and 30 characters", zap.Int("length", len(value)))
	}

	if !usernameRegex.MatchString(value) {
		return "", errcode.NewInvalidArgument("username can only contain alphanumeric characters and underscores")
	}

	return Username(value), nil
}

func (u Username) String() string {
	return string(u)
}

func (u Username) Length() int {
	return len(u)
}
