package query

import (
	"context"

	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
)

type UserQuery interface {
	GetUser(ctx context.Context, req *dto.GetUserRequest) (*dto.GetUserResponse, error)
	BatchGetUsers(ctx context.Context, req *dto.BatchGetUsersRequest) (*dto.BatchGetUsersResponse, error)
	ListUsers(ctx context.Context, req *dto.ListUsersRequest) (*dto.ListUsersResponse, error)
}

type UserProfileQuery interface {
	GetUserProfile(ctx context.Context, req *dto.GetUserProfileRequest) (*dto.GetUserProfileResponse, error)
}
