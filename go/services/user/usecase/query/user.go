package query

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/go/services/user/usecase/mapper"
)

var _ UserQuery = (*UserQueryImpl)(nil)

type UserQueryImpl struct {
	userRepository UserReader
}

func NewUserQuery(userReadRepository UserReader) UserQuery {
	return &UserQueryImpl{
		userRepository: userReadRepository,
	}
}

func (q *UserQueryImpl) GetUser(ctx context.Context, req *dto.GetUserRequest) (*dto.GetUserResponse, error) {
	user, err := q.userRepository.Get(ctx, req.ID)
	if err != nil {
		return nil, errcode.New(err)
	}
	return &dto.GetUserResponse{
		User: mapper.ToUserDTOFromReadModel(user),
	}, nil
}

func (q *UserQueryImpl) BatchGetUsers(ctx context.Context, req *dto.BatchGetUsersRequest) (*dto.BatchGetUsersResponse, error) {
	users, err := q.userRepository.BatchGet(ctx, req.IDs)
	if err != nil {
		return nil, errcode.New(err)
	}
	return &dto.BatchGetUsersResponse{
		Users: mapper.ToUserDTOsFromReadModel(users),
	}, nil
}

func (q *UserQueryImpl) ListUsers(ctx context.Context, req *dto.ListUsersRequest) (*dto.ListUsersResponse, error) {
	if req == nil {
		req = &dto.ListUsersRequest{}
	}
	users, err := q.userRepository.List(ctx, &ListUsersParams{
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
		Filter:    req.Filter,
		OrderBy:   req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return &dto.ListUsersResponse{
		Users: mapper.ToUserDTOsFromReadModel(users),
	}, nil
}
