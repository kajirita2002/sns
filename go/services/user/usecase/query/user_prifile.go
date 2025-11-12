package query

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/mapper"
)

type UserProfileQueryImpl struct {
	userProfileRepository UserProfileReader
}

func NewUserProfileQuery(userProfileRepository UserProfileReader) UserProfileQuery {
	return &UserProfileQueryImpl{
		userProfileRepository: userProfileRepository,
	}
}

func (q *UserProfileQueryImpl) GetUserProfile(ctx context.Context, req *dto.GetUserProfileRequest) (*dto.GetUserProfileResponse, error) {
	userProfile, err := q.userProfileRepository.Get(ctx, req.UserID)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.GetUserProfileResponse{
		UserProfile: mapper.ToUserProfileDTO(userProfile),
	}, nil
}
