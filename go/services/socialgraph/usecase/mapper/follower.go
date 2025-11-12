package mapper

import (
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

func ToFollowerDTO(follower *readmodel.Follower) *dto.Follower {
	if follower == nil {
		return nil
	}
	return &dto.Follower{
		UserID:       follower.UserID,
		Username:     follower.Username,
		Bio:          follower.Bio,
		Email:        follower.Email,
		CreatedAt:    follower.CreatedAt,
		IsFollowing:  follower.IsFollowing,
		IsFollowed:   follower.IsFollowed,
		FlowerCount:  follower.FlowerCount,
		FlowingCount: follower.FlowingCount,
	}
}

func ToFollowerDTOs(followers readmodel.Followers) []*dto.Follower {
	dtos := make([]*dto.Follower, len(followers))
	for i := range followers {
		dtos[i] = ToFollowerDTO(followers[i])
	}
	return dtos
}

func ToFollowerPageDTO(followerPage *readmodel.FollowerPage) *dto.FollowerPage {
	if followerPage == nil {
		return nil
	}
	return &dto.FollowerPage{
		Followers:  ToFollowerDTOs(followerPage.Followers),
		NextCursor: followerPage.NextCursor,
	}
}

func ToFollowerModel(dto *dto.Follower) *readmodel.Follower {
	if dto == nil {
		return nil
	}
	return &readmodel.Follower{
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

func ToFollowerModels(dtos []*dto.Follower) readmodel.Followers {
	followers := make(readmodel.Followers, len(dtos))
	for i := range dtos {
		followers[i] = ToFollowerModel(dtos[i])
	}
	return followers
}
