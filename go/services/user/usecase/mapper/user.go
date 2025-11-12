package mapper

import (
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

func ToUserDTOFromDomain(user *model.User) *dto.User {
	return &dto.User{
		ID:        user.ID.String(),
		Username:  user.Username.String(),
		Email:     user.Email.String(),
		Bio:       user.Bio.String(),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToUserDTOsFromDomain(users model.Users) []*dto.User {
	userDTOs := make([]*dto.User, len(users))
	for i, user := range users {
		userDTOs[i] = ToUserDTOFromDomain(user)
	}
	return userDTOs
}

func ToUserDTOFromReadModel(user *readmodel.User) *dto.User {
	if user == nil {
		return nil
	}
	return &dto.User{
		ID:        user.UserID,
		Username:  user.Username,
		Email:     user.Email,
		Bio:       user.Bio,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToUserDTOsFromReadModel(users readmodel.Users) []*dto.User {
	userDTOs := make([]*dto.User, len(users))
	for i, user := range users {
		userDTOs[i] = ToUserDTOFromReadModel(user)
	}
	return userDTOs
}

func ToUserReadModel(dto *dto.User) *readmodel.User {
	return &readmodel.User{
		UserID:    dto.ID,
		Username:  dto.Username,
		Email:     dto.Email,
		Bio:       dto.Bio,
		CreatedAt: dto.CreatedAt,
		UpdatedAt: dto.UpdatedAt,
	}
}
