package command

import (
	"context"

	"github.com/kajirita2002/sns/go/services/post/usecase/dto"
)

type PostCommandUsecase interface {
	CreatePost(ctx context.Context, req *dto.CreatePostRequest) (*dto.CreatePostResponse, error)
	GetPost(ctx context.Context, req *dto.GetPostRequest) (*dto.GetPostResponse, error)
	BatchGetPosts(ctx context.Context, req *dto.BatchGetPostsRequest) (*dto.BatchGetPostsResponse, error)
	UpdatePost(ctx context.Context, req *dto.UpdatePostRequest) (*dto.UpdatePostResponse, error)
	DeletePost(ctx context.Context, req *dto.DeletePostRequest) error
	ListPosts(ctx context.Context, req *dto.ListPostsRequest) (*dto.ListPostsResponse, error)
}
