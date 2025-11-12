package query

import (
	"context"

	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
)

type FollowerPageQuery interface {
	GetFollowerPage(ctx context.Context, req *dto.GetFollowerPageRequest) (*dto.GetFollowerPageResponse, error)
}

type FolloweePageQuery interface {
	GetFolloweePage(ctx context.Context, req *dto.GetFolloweePageRequest) (*dto.GetFolloweePageResponse, error)
}

type FollowQuery interface {
	FollowerPageQuery
	FolloweePageQuery
}
