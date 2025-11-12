package command

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/pkg/uow"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/model"
	repository "github.com/kajirita2002/sns/go/services/socialgraph/domain/repository"
	"github.com/kajirita2002/sns/go/services/socialgraph/domain/service"
	"github.com/kajirita2002/sns/go/services/socialgraph/usecase/dto"
)

var _ FollowCommandUsecase = (*FollowCommandUsecaseImpl)(nil)

type FollowCommandUsecaseImpl struct {
	followEdgeRepository repository.FollowEdgeRepository
	userRepository       repository.UserRepository
	followService        service.FollowService
	uow                  uow.UnitOfWork
}

func NewFollowCommandUsecase(
	followEdgeRepository repository.FollowEdgeRepository,
	userRepository repository.UserRepository,
	followService service.FollowService,
	uow uow.UnitOfWork,
) FollowCommandUsecase {
	return &FollowCommandUsecaseImpl{
		followEdgeRepository: followEdgeRepository,
		userRepository:       userRepository,
		followService:        followService,
		uow:                  uow,
	}
}

func (u *FollowCommandUsecaseImpl) FollowUser(ctx context.Context, req *dto.FollowUserRequest) (*dto.FollowUserResponse, error) {
	actorID, err := model.NewUserID(req.ActorID)
	if err != nil {
		return nil, errcode.New(err)
	}
	targetID, err := model.NewUserID(req.TargetID)
	if err != nil {
		return nil, errcode.New(err)
	}

	followEdge, err := u.followService.CanFollow(ctx, actorID, targetID)
	if err != nil {
		return nil, errcode.New(err)
	}

	txErr := u.withTx(ctx, func(txCtx context.Context) error {
		if _, err := u.followEdgeRepository.Create(txCtx, followEdge); err != nil {
			return errcode.New(err)
		}
		if err := u.userRepository.IncrementFollowerCount(txCtx, targetID); err != nil {
			return errcode.New(err)
		}
		if err := u.userRepository.IncrementFolloweeCount(txCtx, actorID); err != nil {
			return errcode.New(err)
		}
		return nil
	})
	if txErr != nil {
		return nil, errcode.New(txErr)
	}

	return &dto.FollowUserResponse{}, nil
}

func (u *FollowCommandUsecaseImpl) UnfollowUser(ctx context.Context, req *dto.UnfollowUserRequest) (*dto.UnfollowUserResponse, error) {
	actorID, err := model.NewUserID(req.ActorID)
	if err != nil {
		return nil, errcode.New(err)
	}
	targetID, err := model.NewUserID(req.TargetID)
	if err != nil {
		return nil, errcode.New(err)
	}

	followEdge, err := u.followService.CanUnfollow(ctx, actorID, targetID)
	if err != nil {
		return nil, errcode.New(err)
	}

	txErr := u.withTx(ctx, func(txCtx context.Context) error {
		if err := u.followEdgeRepository.Delete(txCtx, followEdge.GetID()); err != nil {
			return errcode.New(err)
		}
		if err := u.userRepository.DecrementFollowerCount(txCtx, targetID); err != nil {
			return errcode.New(err)
		}
		if err := u.userRepository.DecrementFolloweeCount(txCtx, actorID); err != nil {
			return errcode.New(err)
		}
		return nil
	})
	if txErr != nil {
		return nil, errcode.New(txErr)
	}

	return &dto.UnfollowUserResponse{}, nil
}

func (u *FollowCommandUsecaseImpl) withTx(ctx context.Context, f func(txCtx context.Context) error) error {
	if u.uow == nil {
		return f(ctx)
	}
	return u.uow.DoInTx(ctx, f)
}
