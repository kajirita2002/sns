package postgres

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/post/domain/model"
	"github.com/kajirita2002/sns/go/services/post/domain/repository"
	"github.com/kajirita2002/sns/go/services/post/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/post/infrastructure/postgres/mapper"
)

var _ repository.PostRepository = (*PostRepository)(nil)

type PostRepository struct {
	*base[dto.Post, *dto.Post, dto.Posts]
	now func() time.Time
}

func NewPostRepository(read, write *pgxpool.Pool) *PostRepository {
	return &PostRepository{
		base: newBase[dto.Post, *dto.Post, dto.Posts](read, write, "Posts", true),
		now:  time.Now,
	}
}

func (r *PostRepository) Create(ctx context.Context, post *model.Post) (*model.Post, error) {
	postDTO := mapper.ToPostDTO(post)
	createdPost, err := r.base.create(ctx, postDTO)
	if err != nil {
		return nil, err
	}
	return mapper.ToPostModel(createdPost), nil
}

func (r *PostRepository) Get(ctx context.Context, id model.PostID) (*model.Post, error) {
	postDTO, err := r.base.get(ctx, id.String())
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPostModel(postDTO), nil
}

func (r *PostRepository) BatchGet(ctx context.Context, ids model.PostIDs) (model.Posts, error) {
	postDTOs, err := r.base.BatchGet(ctx, ids.Strings())
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPostModels(postDTOs), nil
}

func (r *PostRepository) Update(ctx context.Context, post *model.Post) (*model.Post, error) {
	update := map[string]any{
		"Title":     post.GetTitle(),
		"Body":      post.GetBody(),
		"UpdatedAt": sq.Expr("EXTRACT(EPOCH FROM NOW())"),
	}

	updatedPost, err := r.base.update(ctx, post.GetID(), update)
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPostModel(updatedPost), nil
}

func (r *PostRepository) Delete(ctx context.Context, id model.PostID) error {
	if err := r.base.delete(ctx, id.String()); err != nil {
		return errcode.New(err)
	}
	return nil
}

func (r *PostRepository) newListParams(params *repository.PostParams) *listParams {
	const capacity = 1
	pred := make(sq.And, 0, capacity)
	pred = append(pred, sq.Eq{"DeletedAt": 0})

	return &listParams{
		limit:   params.PageSize,
		offset:  params.PageToken,
		pred:    pred,
		orderBy: params.OrderBy,
	}
}

func (r *PostRepository) List(ctx context.Context, params *repository.PostParams) (model.Posts, error) {
	postsDTO, err := r.base.list(ctx, r.newListParams(params))
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPostModels(postsDTO), nil
}
