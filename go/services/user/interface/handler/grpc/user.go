package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/usecase/dto"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

func (s *Service) CreateUser(ctx context.Context, req *usergrpc.CreateUserRequest) (*usergrpc.CreateUserResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.userCommand.CreateUser(ctx, &dto.CreateUserRequest{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.CreateUserResponse{
		User: toUser(resp.User),
	}, nil
}

func (s *Service) GetUser(ctx context.Context, req *usergrpc.GetUserRequest) (*usergrpc.GetUserResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.userQuery.GetUser(ctx, &dto.GetUserRequest{
		ID: req.Id,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.GetUserResponse{
		User: toUser(resp.User),
	}, nil
}

func (s *Service) BatchGetUsers(ctx context.Context, req *usergrpc.BatchGetUsersRequest) (*usergrpc.BatchGetUsersResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.userQuery.BatchGetUsers(ctx, &dto.BatchGetUsersRequest{
		IDs: req.Ids,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.BatchGetUsersResponse{
		Users: toUsers(resp.Users),
	}, nil
}

func (s *Service) UpdateUser(ctx context.Context, req *usergrpc.UpdateUserRequest) (*usergrpc.UpdateUserResponse, error) {
	if req == nil || req.User == nil {
		return nil, errcode.NewInvalidArgument("request and user are required")
	}

	resp, err := s.userCommand.UpdateUser(ctx, &dto.UpdateUserRequest{
		ID:       req.User.Id,
		Username: req.User.Username,
		Email:    req.User.Email,
		Bio:      req.User.Bio,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.UpdateUserResponse{
		User: toUser(resp.User),
	}, nil
}

func (s *Service) DeleteUser(ctx context.Context, req *usergrpc.DeleteUserRequest) (*usergrpc.DeleteUserResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	if _, err := s.userCommand.DeleteUser(ctx, &dto.DeleteUserRequest{
		ID: req.Id,
	}); err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.DeleteUserResponse{}, nil
}

func (s *Service) ListUsers(ctx context.Context, req *usergrpc.ListUsersRequest) (*usergrpc.ListUsersResponse, error) {
	if req == nil {
		req = &usergrpc.ListUsersRequest{}
	}

	resp, err := s.userQuery.ListUsers(ctx, &dto.ListUsersRequest{
		PageSize:  int(req.PageSize),
		PageToken: req.PageToken,
		Filter:    req.Filter,
		OrderBy:   req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &usergrpc.ListUsersResponse{
		Users: toUsers(resp.Users),
	}, nil
}

func toUser(user *dto.User) *usergrpc.User {
	if user == nil {
		return nil
	}
	return &usergrpc.User{
		Id:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Bio:      user.Bio,
	}
}

func toUsers(users []*dto.User) []*usergrpc.User {
	grpcUsers := make([]*usergrpc.User, len(users))
	for i, user := range users {
		grpcUsers[i] = toUser(user)
	}
	return grpcUsers
}
