package model

import (
	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type UserID string

type UserIDs []UserID

func NewUserID(value string) (UserID, error) {
	if value == "" {
		return "", errcode.NewInvalidArgument("user ID is required")
	}

	if _, err := uuid.Parse(value); err != nil {
		return "", errcode.NewInvalidArgument("user ID must be a valid UUID", zap.String("userID", value))
	}

	return UserID(value), nil
}

func (id UserID) String() string {
	return string(id)
}

func (id UserID) IsEmpty() bool {
	return id == ""
}

func NewUserIDs(values []string) (UserIDs, error) {
	ids := make(UserIDs, len(values))
	for i, value := range values {
		id, err := NewUserID(value)
		if err != nil {
			return nil, errcode.New(err)
		}
		ids[i] = id
	}
	return ids, nil
}

func (ids UserIDs) Strings() []string {
	return lo.Map(ids, func(id UserID, _ int) string {
		return id.String()
	})
}
