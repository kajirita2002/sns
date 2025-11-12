package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/user/domain/model"
)

type UserRepository interface {
	Get(ctx context.Context, id model.UserID) (*model.User, error)
	Create(ctx context.Context, user *model.User) (*model.User, error)
	Update(ctx context.Context, user *model.User) (*model.User, error)
	Delete(ctx context.Context, id model.UserID) error
	List(ctx context.Context, params *UserParams) (model.Users, error)
	BatchGet(ctx context.Context, ids model.UserIDs) (model.Users, error)

	// Counter updates
	IncrementFollowerCount(ctx context.Context, id model.UserID) error
	DecrementFollowerCount(ctx context.Context, id model.UserID) error
	IncrementFolloweeCount(ctx context.Context, id model.UserID) error
	DecrementFolloweeCount(ctx context.Context, id model.UserID) error
}
