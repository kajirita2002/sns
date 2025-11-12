package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

func (s *Service) GetUserProfile(ctx context.Context, req *usergrpc.GetUserProfileRequest) (*usergrpc.GetUserProfileResponse, error) {
	res, err := s.userProfileQuery.GetUserProfile(ctx, &dto.GetUserProfileRequest{
		UserID: req.UserId,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return &usergrpc.GetUserProfileResponse{
		UserProfile: toUserProfile(res.UserProfile),
	}, nil
}

func toUserProfile(userProfile *dto.UserProfile) *usergrpc.UserProfile {
	if userProfile == nil {
		return nil
	}
	return &usergrpc.UserProfile{
		UserId:       userProfile.UserID,
		Username:     userProfile.Username,
		Bio:          userProfile.Bio,
		Email:        userProfile.Email,
		CreatedAt:    userProfile.CreatedAt,
		UpdatedAt:    userProfile.UpdatedAt,
		FlowerCount:  userProfile.FlowerCount,
		FlowingCount: userProfile.FlowingCount,
	}
}
