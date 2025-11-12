package repository

import (
	"context"

	"github.com/kajirita2002/sns/go/services/post/domain/model"
)

type PostRepository interface {
	Create(ctx context.Context, post *model.Post) (*model.Post, error)
	Get(ctx context.Context, id model.PostID) (*model.Post, error)
	BatchGet(ctx context.Context, ids model.PostIDs) (model.Posts, error)
	Update(ctx context.Context, post *model.Post) (*model.Post, error)
	Delete(ctx context.Context, id model.PostID) error
	List(ctx context.Context, params *PostParams) (model.Posts, error)
}
