package command

import (
	"context"

	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
)

type FollowCommandUsecase interface {
	FollowUser(ctx context.Context, req *dto.FollowUserRequest) (*dto.FollowUserResponse, error)
	UnfollowUser(ctx context.Context, req *dto.UnfollowUserRequest) (*dto.UnfollowUserResponse, error)
}
