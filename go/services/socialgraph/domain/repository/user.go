package repository

import (
	"context"

	usermodel "github.com/kajirita2002/sns/go/services/user/domain/model"
)

type UserRepository interface {
	Get(ctx context.Context, id usermodel.UserID) (*usermodel.User, error)
	IncrementFollowerCount(ctx context.Context, id usermodel.UserID) error
	DecrementFollowerCount(ctx context.Context, id usermodel.UserID) error
	IncrementFolloweeCount(ctx context.Context, id usermodel.UserID) error
	DecrementFolloweeCount(ctx context.Context, id usermodel.UserID) error
}
