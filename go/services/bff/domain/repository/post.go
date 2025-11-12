package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) (*model.Post, error)
	Get(ctx context.Context, id string) (*model.Post, error)
	BatchGet(ctx context.Context, ids []string) (model.Posts, error)
	Update(ctx context.Context, post *model.Post) (*model.Post, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int32) (model.PostConnection, error)
}
