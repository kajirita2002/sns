package mapper

import (
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

func ToFollowerModel(dtoFollower *dto.Follower) *readmodel.Follower {
	if dtoFollower == nil {
		return nil
	}
	return &readmodel.Follower{
		UserID:       dtoFollower.UserID,
		Username:     dtoFollower.Username,
		Bio:          dtoFollower.Bio,
		Email:        dtoFollower.Email,
		CreatedAt:    dtoFollower.CreatedAt,
		IsFollowing:  dtoFollower.IsFollowing,
		IsFollowed:   dtoFollower.IsFollowed,
		FlowerCount:  dtoFollower.FlowerCount,
		FlowingCount: dtoFollower.FlowingCount,
	}
}

func ToFollowerPageModel(followers dto.Followers, next string) *readmodel.FollowerPage {
	models := make(readmodel.Followers, len(followers))
	for i := range followers {
		models[i] = ToFollowerModel(followers[i])
	}
	return &readmodel.FollowerPage{
		Followers:  models,
		NextCursor: next,
	}
}
