package query

import (
	"context"

	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/readmodel"
)

type FollowerPageReader interface {
	Get(ctx context.Context, params *GetFollowerPageParams) (*readmodel.FollowerPage, error)
}

type GetFollowerPageParams struct {
	UserID   string
	Cursor   string
	PageSize int32
	OrderBy  string
}

type FolloweePageReader interface {
	Get(ctx context.Context, params *GetFolloweePageParams) (*readmodel.FolloweePage, error)
}

type GetFolloweePageParams struct {
	UserID   string
	Cursor   string
	PageSize int32
	OrderBy  string
}

type FollowRelationshipReader interface {
	FollowerPageReader
	FolloweePageReader
}
