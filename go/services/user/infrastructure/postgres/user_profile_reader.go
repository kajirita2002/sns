package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5"
	sq "github.com/Masterminds/squirrel"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/user/infrastructure/postgres/mapper"
	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
)

var _ query.UserProfileReader = (*UserProfileReader)(nil)

type UserProfileReader struct {
	read *pgxpool.Pool
	tokenSecret []byte
}

func NewUserProfileRepository(read, write *pgxpool.Pool, tokenSecret []byte) *UserProfileReader {
	return &UserProfileReader{
		read: read,
		tokenSecret: tokenSecret,
	}
}

func (u *UserProfileReader) Get(ctx context.Context, id string) (*readmodel.UserProfile, error) {
	sql, args, err := u.buildGetUserProfileQuery(id)
	if err != nil {
		return nil, errcode.New(err)
	}

	rows, err := u.read.Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()

	userProfileDTO, err := pgx.CollectOneRow(rows, rowToAddrOfStructByName[dto.UserProfile])	
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToUserProfileModel(userProfileDTO), nil	
}


func (u *UserProfileReader) buildGetUserProfileQuery(id string) (string, []any, error) {
	return sq.Select(
		"u.Id AS user_id",
		"u.Username AS username",
		"u.Email AS email",
		"u.Bio AS bio",
		"u.CreatedAt AS created_at",
		"u.UpdatedAt AS updated_at",
		"COUNT(DISTINCT follower_edges.Id) AS follower_count",
		"COUNT(DISTINCT followee_edges.Id) AS following_count",
	).
		From("Users u").
		LeftJoin("FollowEdges follower_edges ON follower_edges.Followee = u.Id AND follower_edges.DeletedAt = 0").
		LeftJoin("FollowEdges followee_edges ON followee_edges.Follower = u.Id AND followee_edges.DeletedAt = 0").
		Where(sq.And{
			sq.Eq{"u.Id": id},
			sq.Eq{"u.DeletedAt": 0},
		}).
		GroupBy("u.Id", "u.Username", "u.Email", "u.Bio", "u.CreatedAt", "u.UpdatedAt").PlaceholderFormat(sq.Dollar).ToSql()
}