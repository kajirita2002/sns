package postgres

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/infrastructure/postgres/mapper"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/query"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

type sortFollowerConfig struct {
	Clause string
}

var sortFollowerConfigs = map[sortKey]sortFollowerConfig{
	sortCreatedDesc: {Clause: "fe.created_at DESC, u.id DESC"},
	sortCreatedAsc:  {Clause: "fe.created_at ASC, u.id ASC"},
	sortIdDesc:      {Clause: "u.id DESC"},
	sortIdAsc:       {Clause: "u.id ASC"},
}

type followerCursor struct {
	LastCreatedAt  int64   `json:"last_created_at"`
	LastFollowerID string  `json:"last_follower_id"`
	Order          sortKey `json:"order"`
}

var _ query.FollowerPageReader = (*FollowerPageReader)(nil)

type FollowerPageReader struct {
	read        *pgxpool.Pool
	tokenSecret []byte
}

func NewFollowerPageReader(read *pgxpool.Pool, tokenSecret []byte) query.FollowerPageReader {
	return &FollowerPageReader{read: read, tokenSecret: tokenSecret}
}

func (f *FollowerPageReader) Get(
	ctx context.Context, params *query.GetFollowerPageParams,
) (*readmodel.FollowerPage, error) {
	pageSize := normalizePageSize(params.PageSize)
	order, err := resolveOrder(params.OrderBy)
	if err != nil {
		return nil, errcode.NewInternal(err.Error())
	}

	sql, args, err := f.buildListFollowersQuery(params, pageSize, order)
	if err != nil {
		return nil, errcode.New(err)
	}

	rows, err := f.read.Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()

	followers, err := pgx.CollectRows(rows, rowToAddrOfStructByName[dto.Follower])
	if err != nil {
		return nil, errcode.New(err)
	}

	hasNext := len(followers) > pageSize
	if hasNext {
		followers = followers[:pageSize]
	}

	var next string
	if hasNext && len(followers) > 0 {
		last := followers[len(followers)-1]
		cur := followerCursor{
			LastCreatedAt:  last.CreatedAt,
			LastFollowerID: last.UserID,
			Order:          order,
		}
		tok, e := f.encodeToken(cur)
		if e != nil {
			return nil, errcode.New(e)
		}
		next = tok
	}

	return mapper.ToFollowerPageModel(followers, next), nil
}

func (f *FollowerPageReader) buildListFollowersQuery(
	params *query.GetFollowerPageParams, pageSize int, order sortKey,
) (string, []any, error) {
	limit := uint64(pageSize + 1)

	cfg, ok := sortFollowerConfigs[order]
	if !ok {
		return "", nil, errcode.NewInternal("invalid sort config")
	}

	followeeID, err := strconv.ParseInt(params.UserID, 10, 64)
	if err != nil {
		return "", nil, errcode.NewInternal("invalid user id")
	}

	b := sq.
		Select(
			"u.id::text AS user_id",
			"fe.created_at AS created_at",
		).
		From("FollowEdges fe").
		Join("Users u ON u.id = fe.follower").
		Where(sq.Eq{"fe.followee": followeeID}).
		OrderBy(cfg.Clause).
		Limit(limit).
		PlaceholderFormat(sq.Dollar)

	if tok := params.Cursor; tok != "" {
		cur, derr := f.decodeToken(tok)
		if derr != nil {
			return "", nil, errcode.New(derr)
		}
		if cur.Order != order {
			return "", nil, errcode.NewFailedPrecondition("mismatch cursor order")
		}

		op, err := getKeysetOp(order)
		if err != nil {
			return "", nil, errcode.New(err)
		}

		switch order {
		case sortCreatedDesc, sortCreatedAsc:
			lastID, err := strconv.ParseInt(cur.LastFollowerID, 10, 64)
			if err != nil {
				return "", nil, errcode.NewInternal("invalid cursor id")
			}
			b = b.Where(sq.Expr("(fe.created_at, u.id) "+op+" (?, ?)", cur.LastCreatedAt, lastID))
		case sortIdDesc, sortIdAsc:
			lastID, err := strconv.ParseInt(cur.LastFollowerID, 10, 64)
			if err != nil {
				return "", nil, errcode.NewInternal("invalid cursor id")
			}
			b = b.Where(sq.Expr("u.id "+op+" ?", lastID))
		default:
			return "", nil, errcode.NewInternal("unsupported sort key")
		}
	}

	return b.ToSql()
}

func (f *FollowerPageReader) encodeToken(cur followerCursor) (string, error) {
	payload, err := json.Marshal(cur)
	if err != nil {
		return "", err
	}

	sig := f.sign(payload)
	token := append(payload, sig...)
	return base64.RawURLEncoding.EncodeToString(token), nil
}

func (f *FollowerPageReader) decodeToken(token string) (followerCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return followerCursor{}, err
	}

	if len(decoded) < sha256.Size {
		return followerCursor{}, errcode.NewInternal("token too short")
	}

	payload := decoded[:len(decoded)-sha256.Size]
	sig := decoded[len(decoded)-sha256.Size:]

	expected := f.sign(payload)
	if !hmac.Equal(sig, expected) {
		return followerCursor{}, errcode.NewInternal("invalid token signature")
	}

	var cur followerCursor
	if err := json.Unmarshal(payload, &cur); err != nil {
		return followerCursor{}, err
	}
	return cur, nil
}

func (f *FollowerPageReader) sign(payload []byte) []byte {
	h := hmac.New(sha256.New, f.tokenSecret)
	h.Write(payload)
	return h.Sum(nil)
}
