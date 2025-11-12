package usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

// UserUsecase handles user-related business logic coordination
type UserUsecase interface {
	GetUser(ctx context.Context, id string) (*model.User, error)
	ListUsers(ctx context.Context, first int32, after string) (*model.UserConnection, error)
	CreateUser(ctx context.Context, input *model.User) (*model.User, error)
	UpdateUser(ctx context.Context, id string, input *model.User) (*model.User, error)
	DeleteUser(ctx context.Context, id string) error

	FollowUser(ctx context.Context, userID string) error
	UnfollowUser(ctx context.Context, userID string) error
	GetFollowerPage(ctx context.Context, userID string, first int32, after string) (*model.FollowPage, error)
	GetFolloweePage(ctx context.Context, userID string, first int32, after string) (*model.FolloweePage, error)
}

type userUsecaseImpl struct {
	userRepository repository.UserRepository
}

// NewUserUsecase creates a new user usecase
func NewUserUsecase(userRepository repository.UserRepository) UserUsecase {
	return &userUsecaseImpl{
		userRepository: userRepository,
	}
}

func (u *userUsecaseImpl) GetUser(ctx context.Context, id string) (*model.User, error) {
	return u.userRepository.Get(ctx, id)
}

func (u *userUsecaseImpl) ListUsers(ctx context.Context, first int32, after string) (*model.UserConnection, error) {
	return u.userRepository.List(ctx, first, after)
}

func (u *userUsecaseImpl) Cr	eateUser(ctx context.Context, input *model.User) (*model.User, error) {
	return u.userRepository.Create(ctx, input)
}

func (u *userUsecaseImpl) UpdateUser(ctx context.Context, id string, input *model.User) (*model.User, error) {
	return u.userRepository.Update(ctx, input)
}

func (u *userUsecaseImpl) DeleteUser(ctx context.Context, id string) error {
	return u.userRepository.Delete(ctx, id)
}

func (u *userUsecaseImpl) FollowUser(ctx context.Context, userID string) error {
	return u.userRepository.Follow(ctx, userID)
}

func (u *userUsecaseImpl) UnfollowUser(ctx context.Context, userID string) error {
	return u.userRepository.Unfollow(ctx, userID)
}
}

func (u *userUsecaseImpl) GetFollowerPage(ctx context.Context, userID string, first int32, after string) (*model.FollowPage, error) {
	// Prepare gRPC context with metadata
	return u.userRepository.GetFollowerPage(ctx, userID, first, after)
}

func (u *userUsecaseImpl) GetFolloweePage(ctx context.Context, userID string, first int32, after string) (*model.FolloweePage, error) {
	return u.userRepository.GetFolloweePage(ctx, userID, first, after)
}

	// Use FieldMask if not provided
	if input.UpdateMask == nil {
		input.UpdateMask = &fieldmaskpb.FieldMask{
			Paths: extractUpdatePaths(input),
		}
	}

	resp, err := u.userClient.UpdateUser(ctx, &usergrpc.UpdateUserRequest{
		Id:       id,
		Username: input.Username,
		Email:    input.Email,
		Bio:      input.Bio,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return resp.User, nil

	resp, err := u.userClient.UpdateUser(ctx, &usergrpc.UpdateUserRequest{
		Id:       id,
		Username: input.Username,
		Email:    input.Email,
		Bio:      input.Bio,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return resp.User, nil
}

func (u *userUsecaseImpl) DeleteUser(ctx context.Context, id string) error {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	_, err := u.userClient.DeleteUser(ctx, &usergrpc.DeleteUserRequest{
		Id: id,
	})
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

// extractUpdatePaths extracts the fields that are being updated
func extractUpdatePaths(req *usergrpc.UpdateUserRequest) []string {
	var paths []string

	if req.Username != "" {
		paths = append(paths, "username")
	}
	if req.Email != "" {
		paths = append(paths, "email")
	}
	if req.FirstName != "" {
		paths = append(paths, "first_name")
	}
	if req.LastName != "" {
		paths = append(paths, "last_name")
	}
	if req.Bio != "" {
		paths = append(paths, "bio")
	}
	if req.AvatarUrl != "" {
		paths = append(paths, "avatar_url")
	}
	if req.Status != usergrpc.UserStatus_USER_STATUS_UNSPECIFIED {
		paths = append(paths, "status")
	}
	if req.Role != usergrpc.Role_ROLE_UNSPECIFIED {
		paths = append(paths, "role")
	}

	return paths
}
