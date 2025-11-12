package query

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/mapper"
)

type FollowerPageQueryImpl struct {
	reader FollowerPageReader
}

func NewFollowerPageQuery(reader FollowerPageReader) FollowerPageQuery {
	return &FollowerPageQueryImpl{reader: reader}
}

func (q *FollowerPageQueryImpl) GetFollowerPage(ctx context.Context, req *dto.GetFollowerPageRequest) (*dto.GetFollowerPageResponse, error) {
	followerPage, err := q.reader.Get(ctx, &GetFollowerPageParams{
		UserID:   req.UserID,
		Cursor:   req.Cursor,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return &dto.GetFollowerPageResponse{FollowerPage: mapper.ToFollowerPageDTO(followerPage)}, nil
}
