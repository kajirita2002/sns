package mapper

import (
	"github.com/google/uuid"

	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/dto"
)

func ToFollowEdgeDTO(edge *model.FollowEdge) *dto.FollowEdge {
	if edge == nil {
		return nil
	}
	id := edge.GetID()
	if id.IsEmpty() {
		uid := uuid.New().String()
		id = model.FollowEdgeID(uid)
	}
	return &dto.FollowEdge{
		ID:       id.String(),
		Follower: edge.Follower.String(),
		Followee: edge.Followee.String(),
	}
}

func ToFollowEdgeModel(edge *dto.FollowEdge) *model.FollowEdge {
	if edge == nil {
		return nil
	}
	id, _ := model.NewFollowEdgeID(edge.ID)
	return &model.FollowEdge{
		ID:        id,
		Follower:  model.UserID(edge.Follower),
		Followee:  model.UserID(edge.Followee),
		CreatedAt: edge.CreatedAt,
	}
}

func ToFollowEdgeModels(edges dto.FollowEdges) model.FollowEdges {
	models := make(model.FollowEdges, len(edges))
	for i := range edges {
		models[i] = ToFollowEdgeModel(edges[i])
	}
	return models
}
