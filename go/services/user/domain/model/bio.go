package model

import (
	"strings"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type Bio string

const maxBioLength = 500

func NewBio(value string) (Bio, error) {
	value = strings.TrimSpace(value)

	if len(value) > maxBioLength {
		return "", errcode.NewInvalidArgument("bio exceeds maximum length", zap.Int("maxBioLength", maxBioLength), zap.Int("currentLength", len(value)))
	}

	return Bio(value), nil
}

func (b Bio) String() string {
	return string(b)
}

func (b Bio) Length() int {
	return len(b)
}
