package model

import (
	"github.com/google/uuid"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type PostID string

type PostIDs []PostID

func NewPostID(id string) (PostID, error) {
	if id == "" {
		return "", errcode.NewInvalidArgument("post ID is required")
	}

	if _, err := uuid.Parse(id); err != nil {
		return "", errcode.NewInvalidArgument("post ID must be a valid UUID", zap.String("postID", id))
	}

	return PostID(id), nil
}

func (id PostID) String() string {
	return string(id)
}

func (id PostID) IsEmpty() bool {
	return id == ""
}

func NewPostIDs(values []string) (PostIDs, error) {
	ids := make(PostIDs, len(values))
	for i := range values {
		id, err := NewPostID(values[i])
		if err != nil {
			return nil, errcode.New(err)
		}
		ids[i] = id
	}
	return ids, nil
}

func (ids PostIDs) Strings() []string {
	return lo.Map(ids, func(id PostID, _ int) string {
		return id.String()
	})
}
