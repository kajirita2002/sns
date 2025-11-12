package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/command"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/query"
	"github.com/kajirita2002/sns/protogo/socialgraph/socialgraphgrpc"
)

var _ socialgraphgrpc.SocialGraphServiceServer = (*Service)(nil)

type Service struct {
	socialgraphgrpc.UnimplementedSocialGraphServiceServer
	followCommand command.FollowCommandUsecase
	followerQuery query.FollowerPageQuery
	followeeQuery query.FolloweePageQuery
}

func NewService(
	followCommand command.FollowCommandUsecase,
	followerQuery query.FollowerPageQuery,
	followeeQuery query.FolloweePageQuery,
) *Service {
	return &Service{
		followCommand: followCommand,
		followerQuery: followerQuery,
		followeeQuery: followeeQuery,
	}
}

func (s *Service) FollowUser(ctx context.Context, req *socialgraphgrpc.FollowUserRequest) (*socialgraphgrpc.FollowUserResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	_, err := s.followCommand.FollowUser(ctx, &dto.FollowUserRequest{
		ActorID:  req.ActorId,
		TargetID: req.TargetId,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &socialgraphgrpc.FollowUserResponse{}, nil
}

func (s *Service) UnfollowUser(ctx context.Context, req *socialgraphgrpc.UnfollowUserRequest) (*socialgraphgrpc.UnfollowUserResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	_, err := s.followCommand.UnfollowUser(ctx, &dto.UnfollowUserRequest{
		ActorID:  req.ActorId,
		TargetID: req.TargetId,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &socialgraphgrpc.UnfollowUserResponse{}, nil
}

func (s *Service) GetFollowerPage(ctx context.Context, req *socialgraphgrpc.GetFollowerPageRequest) (*socialgraphgrpc.GetFollowerPageResponse, error) {
	if req == nil {
		req = &socialgraphgrpc.GetFollowerPageRequest{}
	}

	resp, err := s.followerQuery.GetFollowerPage(ctx, &dto.GetFollowerPageRequest{
		UserID:   req.UserId,
		ViewerID: req.ViewerUserId,
		Cursor:   req.Cursor,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &socialgraphgrpc.GetFollowerPageResponse{
		FollowerPage: toFollowerPage(resp.FollowerPage),
	}, nil
}

func (s *Service) GetFolloweePage(ctx context.Context, req *socialgraphgrpc.GetFolloweePageRequest) (*socialgraphgrpc.GetFolloweePageResponse, error) {
	if req == nil {
		req = &socialgraphgrpc.GetFolloweePageRequest{}
	}

	resp, err := s.followeeQuery.GetFolloweePage(ctx, &dto.GetFolloweePageRequest{
		UserID:   req.UserId,
		ViewerID: req.ViewerUserId,
		Cursor:   req.Cursor,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &socialgraphgrpc.GetFolloweePageResponse{
		FolloweePage: toFolloweePage(resp.FolloweePage),
	}, nil
}

func toFollowerPage(page *dto.FollowerPage) *socialgraphgrpc.FollowerPage {
	if page == nil {
		return nil
	}
	followers := make([]*socialgraphgrpc.Follower, len(page.Followers))
	for i, follower := range page.Followers {
		followers[i] = toFollower(follower)
	}
	return &socialgraphgrpc.FollowerPage{
		Followers:  followers,
		NextCursor: page.NextCursor,
	}
}

func toFollower(follower *dto.Follower) *socialgraphgrpc.Follower {
	if follower == nil {
		return nil
	}
	return &socialgraphgrpc.Follower{
		UserId:       follower.UserID,
		Username:     follower.Username,
		Bio:          follower.Bio,
		Email:        follower.Email,
		CreatedAt:    follower.CreatedAt,
		IsFollowing:  follower.IsFollowing,
		IsFollowed:   follower.IsFollowed,
		FlowerCount:  follower.FlowerCount,
		FlowingCount: follower.FlowingCount,
	}
}

func toFolloweePage(page *dto.FolloweePage) *socialgraphgrpc.FolloweePage {
	if page == nil {
		return nil
	}
	followees := make([]*socialgraphgrpc.Followee, len(page.Followees))
	for i, followee := range page.Followees {
		followees[i] = toFollowee(followee)
	}
	return &socialgraphgrpc.FolloweePage{
		Followees:  followees,
		NextCursor: page.NextCursor,
	}
}

func toFollowee(followee *dto.Followee) *socialgraphgrpc.Followee {
	if followee == nil {
		return nil
	}
	return &socialgraphgrpc.Followee{
		UserId:       followee.UserID,
		Username:     followee.Username,
		Bio:          followee.Bio,
		Email:        followee.Email,
		CreatedAt:    followee.CreatedAt,
		IsFollowing:  followee.IsFollowing,
		IsFollowed:   followee.IsFollowed,
		FlowerCount:  followee.FlowerCount,
		FlowingCount: followee.FlowingCount,
	}
}
