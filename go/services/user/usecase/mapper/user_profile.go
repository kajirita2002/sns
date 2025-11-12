package mapper

import (
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

func ToUserProfileDTO(userProfile *readmodel.UserProfile) *dto.UserProfile {
	return &dto.UserProfile{
		UserID:   userProfile.UserID,
		Username: userProfile.Username,
		Bio:      userProfile.Bio,
		Email:    userProfile.Email,
		CreatedAt: userProfile.CreatedAt,
		UpdatedAt: userProfile.UpdatedAt,
		FlowerCount: userProfile.FlowerCount,
		FlowingCount: userProfile.FlowingCount,
	}
}

func ToUserProfileModel(dto *dto.UserProfile) *readmodel.UserProfile {
	return &readmodel.UserProfile{
		UserID:   dto.UserID,
		Username: dto.Username,
		Bio:      dto.Bio,
	}
}
