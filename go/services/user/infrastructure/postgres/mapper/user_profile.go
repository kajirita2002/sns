package mapper

import (
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	readmodel "github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

func ToUserProfileDTO(userProfile *readmodel.UserProfile) *dto.UserProfile {
	return &dto.UserProfile{
		UserID:           userProfile.UserID,
		Username:     userProfile.Username,
		Email:        userProfile.Email,
		Bio:          userProfile.Bio,
		CreatedAt:    userProfile.CreatedAt,
		UpdatedAt:    userProfile.UpdatedAt,
		FlowerCount:  userProfile.FlowerCount,
		FlowingCount: userProfile.FlowingCount,
	}
}

func ToUserProfileDTOs(userProfiles []*readmodel.UserProfile) dto.UserProfiles {
	dtos := make(dto.UserProfiles, len(userProfiles))
	for i, userProfile := range userProfiles {
		dtos[i] = ToUserProfileDTO(userProfile)
	}
	return dtos
}

func ToUserProfileModel(userProfileDTO *dto.UserProfile) *readmodel.UserProfile {
	return &readmodel.UserProfile{
		UserID:           userProfileDTO.UserID,
		Username:     userProfileDTO.Username,
		Email:        userProfileDTO.Email,
		Bio:          userProfileDTO.Bio,
		CreatedAt:    userProfileDTO.CreatedAt,
		UpdatedAt:    userProfileDTO.UpdatedAt,
		FlowerCount:  userProfileDTO.FlowerCount,
		FlowingCount: userProfileDTO.FlowingCount,
	}
}

func ToUserProfileModels(userProfileDTOs []*dto.UserProfile) []*readmodel.UserProfile {
	models := make([]*readmodel.UserProfile, len(userProfileDTOs))
	for i, userProfileDTO := range userProfileDTOs {
		models[i] = ToUserProfileModel(userProfileDTO)
	}
	return models
}
