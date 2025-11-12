package mapper

import (
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

func ToFolloweeModel(dtoFollowee *dto.Followee) *readmodel.Followee {
	if dtoFollowee == nil {
		return nil
	}
	return &readmodel.Followee{
		UserID:       dtoFollowee.UserID,
		Username:     dtoFollowee.Username,
		Bio:          dtoFollowee.Bio,
		Email:        dtoFollowee.Email,
		CreatedAt:    dtoFollowee.CreatedAt,
		IsFollowing:  dtoFollowee.IsFollowing,
		IsFollowed:   dtoFollowee.IsFollowed,
		FlowerCount:  dtoFollowee.FlowerCount,
		FlowingCount: dtoFollowee.FlowingCount,
	}
}

func ToFolloweePageModel(followees dto.Followees, next string) *readmodel.FolloweePage {
	models := make(readmodel.Followees, len(followees))
	for i := range followees {
		models[i] = ToFolloweeModel(followees[i])
	}
	return &readmodel.FolloweePage{
		Followees:  models,
		NextCursor: next,
	}
}
