package command

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/mapper"
)

var _ UserCommandUsecase = (*UserUsecaseImpl)(nil)

const (
	defaultPageSize = 10
	maxPageSize     = 100
)

type UserUsecaseImpl struct {
	userRepository repository.UserRepository
}

func NewUserUsecase(userRepository repository.UserRepository) UserCommandUsecase {
	return &UserUsecaseImpl{
		userRepository: userRepository,
	}
}

func (u *UserUsecaseImpl) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*dto.CreateUserResponse, error) {
	user, err := model.NewUser(req.Username, req.Email, req.Bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	createdUser, err := u.userRepository.Create(ctx, user)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.CreateUserResponse{
		User: mapper.ToUserDTOFromDomain(createdUser),
	}, nil
}

func (u *UserUsecaseImpl) UpdateUser(ctx context.Context, req *dto.UpdateUserRequest) (*dto.UpdateUserResponse, error) {
	userID, err := model.NewUserID(req.ID)
	if err != nil {
		return nil, errcode.New(err)
	}

	existingUser, err := u.userRepository.Get(ctx, userID)
	if err != nil {
		return nil, errcode.New(err)
	}

	if existingUser == nil {
		return nil, errcode.NewNotFound("user not found")
	}

	updatedUser, err := existingUser.Update(req.Username, req.Email, req.Bio)
	if err != nil {
		return nil, errcode.New(err)
	}

	savedUser, err := u.userRepository.Update(ctx, updatedUser)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.UpdateUserResponse{
		User: mapper.ToUserDTOFromDomain(savedUser),
	}, nil
}

func (u *UserUsecaseImpl) DeleteUser(ctx context.Context, req *dto.DeleteUserRequest) (*dto.DeleteUserResponse, error) {
	userID, err := model.NewUserID(req.ID)
	if err != nil {
		return nil, errcode.New(err)
	}

	existingUser, err := u.userRepository.Get(ctx, userID)
	if err != nil {
		return nil, errcode.New(err)
	}

	if existingUser == nil {
		return nil, errcode.NewNotFound("user not found")
	}

	if err := u.userRepository.Delete(ctx, userID); err != nil {
		return nil, errcode.New(err)
	}

	return &dto.DeleteUserResponse{}, nil
}
