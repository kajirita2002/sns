package service

import (
	"context"

	"go.uber.org/zap"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
	repository "github.com/kajirita2002/sns/go/services/socialgraph/domain/repository"
)

type FollowService interface {
	CanFollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error)
	CanUnfollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error)
}

type FollowServiceImpl struct {
	followEdgeRepository repository.FollowEdgeRepository
	userRepository       repository.UserRepository
}

func NewFollowService(followEdgeRepository repository.FollowEdgeRepository, userRepository repository.UserRepository) FollowService {
	return &FollowServiceImpl{followEdgeRepository: followEdgeRepository, userRepository: userRepository}
}

func (f *FollowServiceImpl) CanFollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error) {
	if err := f.validateUsersExist(ctx, actorID, targetID); err != nil {
		return nil, errcode.New(err)
	}
	followEdges, err := f.followEdgeRepository.List(ctx, &repository.ListFollowEdgesParams{
		ActorID:  actorID,
		TargetID: targetID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	if len(followEdges) > 0 {
		return nil, errcode.NewAlreadyExists("follow edge already exists", zap.String("id", followEdges[0].GetID().String()))
	}
	followEdge, err := model.NewFollowEdge(actorID, targetID)
	if err != nil {
		return nil, errcode.New(err)
	}
	return followEdge, nil
}

func (f *FollowServiceImpl) CanUnfollow(ctx context.Context, actorID, targetID model.UserID) (*model.FollowEdge, error) {
	if err := f.validateUsersExist(ctx, actorID, targetID); err != nil {
		return nil, errcode.New(err)
	}
	followEdges, err := f.followEdgeRepository.List(ctx, &repository.ListFollowEdgesParams{
		ActorID:  actorID,
		TargetID: targetID,
	})
	if err != nil {
		return nil, errcode.New(err)
	}
	if len(followEdges) != 1 {
		return nil, errcode.NewNotFound("follow edge not found", zap.String("actor_id", actorID.String()), zap.String("target_id", targetID.String()))
	}
	return followEdges[0], nil
}

func (f *FollowServiceImpl) validateUsersExist(ctx context.Context, actorID, targetID model.UserID) error {
	if _, err := f.userRepository.Get(ctx, actorID); err != nil {
		return errcode.New(err)
	}
	if _, err := f.userRepository.Get(ctx, targetID); err != nil {
		return errcode.New(err)
	}
	return nil
}
