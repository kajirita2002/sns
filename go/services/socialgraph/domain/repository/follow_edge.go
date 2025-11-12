package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
)

type FollowEdgeRepository interface {
	List(ctx context.Context, params *ListFollowEdgesParams) (model.FollowEdges, error)
	Create(ctx context.Context, edge *model.FollowEdge) (*model.FollowEdge, error)
	Delete(ctx context.Context, id model.FollowEdgeID) error
}

type ListFollowEdgesParams struct {
	ActorID  model.UserID
	TargetID model.UserID
}
