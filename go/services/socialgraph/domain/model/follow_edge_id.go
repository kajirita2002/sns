package model

import "github.com/kajirita2002/sns/go/pkg/errcode"

type FollowEdgeID string

func NewFollowEdgeID(id string) (FollowEdgeID, error) {
	if id == "" {
		return "", errcode.NewInvalidArgument("id is required")
	}
	return FollowEdgeID(id), nil
}

func (id FollowEdgeID) String() string {
	return string(id)
}

func (id FollowEdgeID) IsEmpty() bool {
	return id == ""
}
