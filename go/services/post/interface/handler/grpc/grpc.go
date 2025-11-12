package grpc

import (
	"github.com/kajirita2002/sns/go/services/post/usecase"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

var _ postgrpc.PostServiceServer = (*Service)(nil)

type Service struct {
	postgrpc.UnimplementedPostServiceServer
	postUsecase usecase.PostUsecase
}

func NewService(postUsecase usecase.PostUsecase) *Service {
	return &Service{postUsecase: postUsecase}
}
