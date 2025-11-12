package model

import (
	"strings"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

const maxTitleLength = 255

type Title string

func NewTitle(value string) (Title, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", errcode.NewInvalidArgument("title is required")
	}

	if len(value) > maxTitleLength {
		return "", errcode.NewInvalidArgument("title exceeds maximum length", zap.Int("maxTitleLength", maxTitleLength), zap.Int("currentLength", len(value)))
	}

	return Title(value), nil
}

func (t Title) String() string {
	return string(t)
}

func (t Title) Length() int {
	return len(t)
}
