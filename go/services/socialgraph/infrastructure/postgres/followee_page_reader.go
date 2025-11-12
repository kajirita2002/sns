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

const (
	defaultPageSize = 10
)

type sortFolloweeConfig struct {
	Clause string
}

var sortFolloweeConfigs = map[sortKey]sortFolloweeConfig{
	sortCreatedDesc: {Clause: "fe.created_at DESC, u.id DESC"},
	sortCreatedAsc:  {Clause: "fe.created_at ASC, u.id ASC"},
	sortIdDesc:      {Clause: "u.id DESC"},
	sortIdAsc:       {Clause: "u.id ASC"},
}

type followeeCursor struct {
	LastCreatedAt  int64   `json:"last_created_at"`
	LastFolloweeID string  `json:"last_followee_id"`
	Order          sortKey `json:"order"`
}

var _ query.FolloweePageReader = (*FolloweePageReader)(nil)

type FolloweePageReader struct {
	read        *pgxpool.Pool
	tokenSecret []byte
}

func NewFolloweePageReader(read *pgxpool.Pool, tokenSecret []byte) query.FolloweePageReader {
	return &FolloweePageReader{read: read, tokenSecret: tokenSecret}
}

func (f *FolloweePageReader) Get(
	ctx context.Context, params *query.GetFolloweePageParams,
) (*readmodel.FolloweePage, error) {
	pageSize := normalizePageSize(params.PageSize)
	order, err := resolveOrder(params.OrderBy)
	if err != nil {
		return nil, errcode.NewInternal(err.Error())
	}

	sql, args, err := f.buildListFolloweesQuery(params, pageSize, order)
	if err != nil {
		return nil, errcode.New(err)
	}

	rows, err := f.read.Query(ctx, sql, args...)
	if err != nil {
		return nil, errcode.New(err)
	}
	defer rows.Close()

	followees, err := pgx.CollectRows(rows, rowToAddrOfStructByName[dto.Followee])
	if err != nil {
		return nil, errcode.New(err)
	}

	hasNext := len(followees) > pageSize
	if hasNext {
		followees = followees[:pageSize]
	}

	var next string
	if hasNext && len(followees) > 0 {
		last := followees[len(followees)-1]
		cur := followeeCursor{
			LastCreatedAt:  last.CreatedAt,
			LastFolloweeID: last.UserID,
			Order:          order,
		}
		tok, e := f.encodeToken(cur)
		if e != nil {
			return nil, errcode.New(e)
		}
		next = tok
	}

	return mapper.ToFolloweePageModel(followees, next), nil
}

func (f *FolloweePageReader) buildListFolloweesQuery(
	params *query.GetFolloweePageParams, pageSize int, order sortKey,
) (string, []any, error) {
	limit := uint64(pageSize + 1)

	cfg, ok := sortFolloweeConfigs[order]
	if !ok {
		return "", nil, errcode.NewInternal("invalid sort config")
	}

	followerID, err := strconv.ParseInt(params.UserID, 10, 64)
	if err != nil {
		return "", nil, errcode.NewInternal("invalid user id")
	}

	b := sq.
		Select(
			"u.id::text AS user_id",
			"fe.created_at AS created_at",
		).
		From("FollowEdges fe").
		Join("Users u ON u.id = fe.followee").
		Where(sq.Eq{"fe.follower": followerID}).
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
			lastID, err := strconv.ParseInt(cur.LastFolloweeID, 10, 64)
			if err != nil {
				return "", nil, errcode.NewInternal("invalid cursor id")
			}
			b = b.Where(sq.Expr("(fe.created_at, u.id) "+op+" (?, ?)", cur.LastCreatedAt, lastID))
		case sortIdDesc, sortIdAsc:
			lastID, err := strconv.ParseInt(cur.LastFolloweeID, 10, 64)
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

func (f *FolloweePageReader) encodeToken(cur followeeCursor) (string, error) {
	payload, err := json.Marshal(cur)
	if err != nil {
		return "", err
	}

	sig := f.sign(payload)
	token := append(payload, sig...)
	return base64.RawURLEncoding.EncodeToString(token), nil
}

func (f *FolloweePageReader) decodeToken(token string) (followeeCursor, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return followeeCursor{}, err
	}

	if len(decoded) < sha256.Size {
		return followeeCursor{}, errcode.NewInternal("token too short")
	}

	payload := decoded[:len(decoded)-sha256.Size]
	sig := decoded[len(decoded)-sha256.Size:]

	expected := f.sign(payload)
	if !hmac.Equal(sig, expected) {
		return followeeCursor{}, errcode.NewInternal("invalid token signature")
	}

	var cur followeeCursor
	if err := json.Unmarshal(payload, &cur); err != nil {
		return followeeCursor{}, err
	}
	return cur, nil
}

func (f *FolloweePageReader) sign(payload []byte) []byte {
	h := hmac.New(sha256.New, f.tokenSecret)
	h.Write(payload)
	return h.Sum(nil)
}
