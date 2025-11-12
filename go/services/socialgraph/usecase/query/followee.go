package query

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/mapper"
)

type FolloweePageQueryImpl struct {
	reader FolloweePageReader
}

func NewFolloweePageQuery(reader FolloweePageReader) FolloweePageQuery {
	return &FolloweePageQueryImpl{reader: reader}
}

func (q *FolloweePageQueryImpl) GetFolloweePage(ctx context.Context, req *dto.GetFolloweePageRequest) (*dto.GetFolloweePageResponse, error) {
	followeePage, err := q.reader.Get(ctx, &GetFolloweePageParams{
		UserID:   req.UserID,
		Cursor:   req.Cursor,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return &dto.GetFolloweePageResponse{FolloweePage: mapper.ToFolloweePageDTO(followeePage)}, nil
}
