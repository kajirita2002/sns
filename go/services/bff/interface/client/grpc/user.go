package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/user/domain/repository"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

var _ repository.UserRepository = (*UserService)(nil)



type UserService struct {
	client usergrpc.UserServiceClient
}

func NewUserService(client usergrpc.UserServiceClient) *UserService {
	return &UserService{client: client}
}

func (s *UserService) CreateUser(ctx context.Context, user *model.User) (*usergrpc.CreateUserResponse, error) {
	resp, err := s.client.CreateUser(ctx, &usergrpc.CreateUserRequest{
		Username: user.Username,
		Email: user.Email,
		Bio: user.Bio,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}


func (s *UserService) GetUser(ctx context.Context, id string) (*usergrpc.GetUserResponse, error) {
	resp, err := s.client.GetUser(ctx, &usergrpc.GetUserRequest{
		Id: id,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

func (s *UserService) BatchGetUsers(ctx context.Context, ids []string) (*usergrpc.BatchGetUsersResponse, error) {
	resp, err := s.client.BatchGetUsers(ctx, &usergrpc.BatchGetUsersRequest{
		Ids: ids,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

func (s *UserService) ListUsers(ctx context.Context, limit, offset int32) (*usergrpc.ListUsersResponse, error) {
	resp, err := s.client.ListUsers(ctx, &usergrpc.ListUsersRequest{
		PageSize: limit,
		PageToken: 
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

func (s *UserService) FollowUser(ctx context.Context, userID string) (*usergrpc.FollowUserResponse, error) {
	resp, err := s.client.FollowUser(ctx, &usergrpc.FollowUserRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

func (s *UserService) UnfollowUser(ctx context.Context, userID string) (*usergrpc.UnfollowUserResponse, error) {
	resp, err := s.client.UnfollowUser(ctx, &usergrpc.UnfollowUserRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}		

func (s *UserService) GetUserProfile(ctx context.Context, userID string) (*usergrpc.GetUserProfileResponse, error) {
	resp, err := s.client.GetUserProfile(ctx, &usergrpc.GetUserProfileRequest{
		UserId: userID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

func (s *UserService) GetFollowerPage(ctx context.Context, userID string, first int32, after string) (*usergrpc.GetFollowerPageResponse, error) {	
	resp, err := s.client.GetFollowerPage(ctx, &usergrpc.GetFollowerPageRequest{
		UserId: userID,
		First: first,
		After: after,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}

	
func (s *UserService) GetFolloweePage(ctx context.Context, userID string, first int32, after string) (*usergrpc.GetFolloweePageResponse, error) {
	resp, err := s.client.GetFolloweePage(ctx, &usergrpc.GetFolloweePageRequest{
		UserId: userID,
		First: first,
		After: after,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	return resp, nil
}