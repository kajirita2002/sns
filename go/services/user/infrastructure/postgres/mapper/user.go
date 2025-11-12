package mapper

import (
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

func ToUserDTO(user *model.User) *dto.User {
	return &dto.User{
		ID:        user.GetID(),
		Username:  user.GetUsername(),
		Email:     user.GetEmail(),
		Bio:       user.GetBio(),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToUserDTOs(users model.Users) dto.Users {
	dtos := make(dto.Users, len(users))
	for i, user := range users {
		dtos[i] = ToUserDTO(user)
	}
	return dtos
}

func ToUserDomainModel(userDTO *dto.User) *model.User {
	return &model.User{
		ID:        model.UserID(userDTO.ID),
		Username:  model.Username(userDTO.Username),
		Email:     model.Email(userDTO.Email),
		Bio:       model.Bio(userDTO.Bio),
		CreatedAt: userDTO.CreatedAt,
		UpdatedAt: userDTO.UpdatedAt,
	}
}

func ToUserDomainModels(userDTOs dto.Users) model.Users {
	users := make(model.Users, len(userDTOs))
	for i := range userDTOs {
		users[i] = ToUserDomainModel(userDTOs[i])
	}
	return users
}

func ToUserReadModel(userDTO *dto.User) *readmodel.User {
	return &readmodel.User{
		UserID:    userDTO.ID,
		Username:  userDTO.Username,
		Bio:       userDTO.Bio,
		CreatedAt: userDTO.CreatedAt,
		UpdatedAt: userDTO.UpdatedAt,
	}
}

func ToUserReadModels(userDTOs dto.Users) readmodel.Users {
	users := make(readmodel.Users, len(userDTOs))
	for i := range userDTOs {
		users[i] = ToUserReadModel(userDTOs[i])
	}
	return users
}
