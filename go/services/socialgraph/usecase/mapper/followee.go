package mapper

import (
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

func ToFolloweeDTO(followee *readmodel.Followee) *dto.Followee {
	if followee == nil {
		return nil
	}
	return &dto.Followee{
		UserID:       followee.UserID,
		Username:     followee.Username,
		Bio:          followee.Bio,
		Email:        followee.Email,
		CreatedAt:    followee.CreatedAt,
		IsFollowing:  followee.IsFollowing,
		IsFollowed:   followee.IsFollowed,
		FlowerCount:  followee.FlowerCount,
		FlowingCount: followee.FlowingCount,
	}
}

func ToFolloweeDTOs(followees readmodel.Followees) []*dto.Followee {
	dtos := make([]*dto.Followee, len(followees))
	for i := range followees {
		dtos[i] = ToFolloweeDTO(followees[i])
	}
	return dtos
}

func ToFolloweePageDTO(followeePage *readmodel.FolloweePage) *dto.FolloweePage {
	if followeePage == nil {
		return nil
	}
	return &dto.FolloweePage{
		Followees:  ToFolloweeDTOs(followeePage.Followees),
		NextCursor: followeePage.NextCursor,
	}
}

func ToFolloweeModel(dto *dto.Followee) *readmodel.Followee {
	if dto == nil {
		return nil
	}
	return &readmodel.Followee{
		UserID:       dto.UserID,
		Username:     dto.Username,
		Bio:          dto.Bio,
		Email:        dto.Email,
		CreatedAt:    dto.CreatedAt,
		IsFollowing:  dto.IsFollowing,
		IsFollowed:   dto.IsFollowed,
		FlowerCount:  dto.FlowerCount,
		FlowingCount: dto.FlowingCount,
	}
}

func ToFolloweeModels(dtos []*dto.Followee) readmodel.Followees {
	followees := make(readmodel.Followees, len(dtos))
	for i := range dtos {
		followees[i] = ToFolloweeModel(dtos[i])
	}
	return followees
}
