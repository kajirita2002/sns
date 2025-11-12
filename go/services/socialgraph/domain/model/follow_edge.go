package model

import "github.com/kajirita2002/sns/go/pkg/errcode"

type FollowEdge struct {
	ID        FollowEdgeID
	Follower  UserID
	Followee  UserID
	CreatedAt int64
}

func NewFollowEdge(follower, followee UserID) (*FollowEdge, error) {
	if follower.IsEmpty() {
		return nil, errcode.NewInvalidArgument("follower is required")
	}
	if followee.IsEmpty() {
		return nil, errcode.NewInvalidArgument("followee is required")
	}
	if follower == followee {
		return nil, errcode.NewInvalidArgument("follower and followee cannot be the same")
	}
	return &FollowEdge{Follower: follower, Followee: followee}, nil
}

type FollowEdges []*FollowEdge

func (e *FollowEdge) GetID() FollowEdgeID {
	if e == nil {
		return ""
	}
	return e.ID
}
