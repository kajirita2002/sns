package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

type UserRepository interface {
	Create(ctx context.Context, user *model.User) (*model.User, error)
	Get(ctx context.Context, id string) (*model.User, error)
	BatchGet(ctx context.Context, ids []string) (model.Users, error)
	Update(ctx context.Context, user *model.User) (*model.User, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int32) (model.UserConnection, error)
}
