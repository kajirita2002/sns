package grpc

import (
	"github.com/kajirita2002/sns/go/services/user/usecase/command"
	"github.com/kajirita2002/sns/go/services/user/usecase/query"
	"github.com/kajirita2002/sns/protogo/user/usergrpc"
)

var _ usergrpc.UserServiceServer = (*Service)(nil)

type Service struct {
	usergrpc.UnimplementedUserServiceServer
	userCommand      command.UserCommandUsecase
	userQuery        query.UserQuery
	userProfileQuery query.UserProfileQuery
}

func NewService(
	userCommand command.UserCommandUsecase,
	userQuery query.UserQuery,
	userProfileQuery query.UserProfileQuery,
) *Service {
	return &Service{
		userCommand:      userCommand,
		userQuery:        userQuery,
		userProfileQuery: userProfileQuery,
	}
}
