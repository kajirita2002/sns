package model

import (
	"strings"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

const maxBodyLength = 1000

type Body string

func NewBody(value string) (Body, error) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", errcode.NewInvalidArgument("body is required")
	}

	if len(value) > maxBodyLength {
		return "", errcode.NewInvalidArgument("body exceeds maximum length", zap.Int("maxBodyLength", maxBodyLength), zap.Int("currentLength", len(value)))
	}

	return Body(value), nil
}

func (b Body) String() string {
	return string(b)
}

func (b Body) Length() int {
	return len(b)
}
