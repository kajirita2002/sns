package model

import (
	"regexp"
	"strings"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type Email string

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func NewEmail(value string) (Email, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", errcode.NewInvalidArgument("email is required")
	}

	if !emailRegex.MatchString(value) {
		return "", errcode.NewInvalidArgument("invalid email format")
	}

	return Email(value), nil
}

func (e Email) String() string {
	return string(e)
}

func (e Email) Length() int {
	return len(e)
}
