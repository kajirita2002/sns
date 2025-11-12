package postgres

import (
	"context"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/domain/model"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/mapper"
)

var _ repository.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	*base[dto.User, *dto.User, dto.Users]
	now func() time.Time
}

func NewUserRepository(read, write *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		base: newBase[dto.User, *dto.User, dto.Users](read, write, "Users", true),
		now:  time.Now,
	}
}

func (u *UserRepository) Get(ctx context.Context, id model.UserID) (*model.User, error) {
	userDTO, err := u.base.get(ctx, id.String())
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserDomainModel(userDTO), nil
}

func (u *UserRepository) Create(ctx context.Context, user *model.User) (*model.User, error) {
	userDTO := mapper.ToUserDTO(user)
	createdUser, err := u.base.create(ctx, userDTO)
	if err != nil {
		return nil, err
	}
	return mapper.ToUserDomainModel(createdUser), nil
}

func (u *UserRepository) Update(ctx context.Context, user *model.User) (*model.User, error) {
	update := map[string]any{
		"Username":  user.GetUsername(),
		"Email":     user.GetEmail(),
		"Bio":       user.GetBio(),
		"UpdatedAt": sq.Expr("EXTRACT(EPOCH FROM NOW())"),
	}

	updatedUser, err := u.base.update(ctx, user.GetID(), update)
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserDomainModel(updatedUser), nil
}

func (u *UserRepository) Delete(ctx context.Context, id model.UserID) error {
	if err := u.base.delete(ctx, id.String()); err != nil {
		return errcode.New(err)
	}
	return nil
}

func (u *UserRepository) List(ctx context.Context, params *repository.UserParams) (model.Users, error) {
	// TODO: Implement this method
	panic("not implemented")
}

func (u *UserRepository) BatchGet(ctx context.Context, ids model.UserIDs) (model.Users, error) {
	userDTOs, err := u.base.BatchGet(ctx, ids.Strings())
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserDomainModels(userDTOs), nil
}

func (u *UserRepository) IncrementFollowerCount(ctx context.Context, id model.UserID) error {
	return u.updateCounter(ctx, id, "FollowerCount", 1)
}

func (u *UserRepository) DecrementFollowerCount(ctx context.Context, id model.UserID) error {
	return u.updateCounter(ctx, id, "FollowerCount", -1)
}

func (u *UserRepository) IncrementFolloweeCount(ctx context.Context, id model.UserID) error {
	return u.updateCounter(ctx, id, "FolloweeCount", 1)
}

func (u *UserRepository) DecrementFolloweeCount(ctx context.Context, id model.UserID) error {
	return u.updateCounter(ctx, id, "FolloweeCount", -1)
}

func (u *UserRepository) updateCounter(ctx context.Context, id model.UserID, column string, delta int) error {
	sql, args, err := u.buildUpdateCounterQuery(id, column, delta)
	if err != nil {
			return errcode.New(err)
	}

	db := u.base.getWriteDB(ctx)
	if _, err := db.Exec(ctx, sql, args...); err != nil {
			return errcode.New(err)
	}
	return nil
}

func (u *UserRepository) buildUpdateCounterQuery(id model.UserID, column string, delta int) (string, []any, error) {
	var valueExpression string
	if delta < 0 {
			valueExpression = fmt.Sprintf("GREATEST(0, %s + ?)", column)
	} else {
			valueExpression = fmt.Sprintf("%s + ?", column)
	}

	return sq.
			Update("Users").
			Set(column, sq.Expr(valueExpression, delta)).
			Where(sq.Eq{"Id": id.String()}).
			PlaceholderFormat(sq.Dollar).
			ToSql()
}