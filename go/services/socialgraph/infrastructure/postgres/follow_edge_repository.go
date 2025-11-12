package postgres

import (
	"context"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
	repository "github.com/kajirita2002/sns/go/services/socialgraph/domain/repository"
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/mapper"
)

var _ repository.FollowEdgeRepository = (*FollowEdgeRepository)(nil)

type FollowEdgeRepository struct {
	*base[dto.FollowEdge, *dto.FollowEdge, dto.FollowEdges]
	now func() time.Time
}

func NewFollowEdgeRepository(read, write *pgxpool.Pool) *FollowEdgeRepository {
	return &FollowEdgeRepository{
		base: newBase[dto.FollowEdge, *dto.FollowEdge, dto.FollowEdges](read, write, "FollowEdges", true),
		now:  time.Now,
	}
}

func (r *FollowEdgeRepository) List(ctx context.Context, params *repository.ListFollowEdgesParams) (model.FollowEdges, error) {
	followEdges, err := r.base.list(ctx, r.newListParams(params))
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToFollowEdgeModels(followEdges), nil
}

func (r *FollowEdgeRepository) newListParams(params *repository.ListFollowEdgesParams) *listParams {
	const capacity = 3
	preds := make(sq.And, 0, capacity)
	if params.ActorID != "" {
		preds = append(preds, sq.Eq{"Follower": params.ActorID.String()})
	}
	if params.TargetID != "" {
		preds = append(preds, sq.Eq{"Followee": params.TargetID.String()})
	}
	preds = append(preds, sq.Eq{"DeletedAt": 0})
	return &listParams{
		pred:    preds,
		orderBy: []string{"Id"},
		limit:   maxPageSize,
		offset:  0,
	}
}

func (r *FollowEdgeRepository) Create(ctx context.Context, edge *model.FollowEdge) (*model.FollowEdge, error) {
	dtoEdge := mapper.ToFollowEdgeDTO(edge)
	created, err := r.base.create(ctx, dtoEdge)
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToFollowEdgeModel(created), nil
}

func (r *FollowEdgeRepository) Delete(ctx context.Context, id model.FollowEdgeID) error {
	return errcode.New(r.base.delete(ctx, id.String()))
}
