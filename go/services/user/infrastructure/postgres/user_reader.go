package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/mapper"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

var _ query.UserReader = (*UserReader)(nil)

type UserReader struct {
	*base[dto.User, *dto.User, dto.Users]
}

func NewUserReader(read *pgxpool.Pool) *UserReader {
	return &UserReader{base: newBase[dto.User, *dto.User, dto.Users](read, nil, "Users", true)}
}

func (u *UserReader) Get(ctx context.Context, id string) (*readmodel.User, error) {
	userDTO, err := u.base.get(ctx, id)
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserReadModel(userDTO), nil
}

func (u *UserReader) BatchGet(ctx context.Context, ids []string) (readmodel.Users, error) {
	userDTOs, err := u.base.BatchGet(ctx, ids)
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserReadModels(userDTOs), nil
}

func (u *UserReader) List(ctx context.Context, params *query.ListUsersParams) (readmodel.Users, error) {
	userDTOs, err := u.base.list(ctx, &listParams{
		limit:    params.PageSize,
		offset:   params.Page,
		orderBy:  []string{params.OrderBy},
		fields:   params.Fields,
		pred:     params.Filter,
		predArgs: params.FilterArgs,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserReadModels(userDTOs), nil
}
