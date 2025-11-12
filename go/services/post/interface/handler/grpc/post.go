package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/post/usecase/dto"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

func (s *Service) CreatePost(ctx context.Context, req *postgrpc.CreatePostRequest) (*postgrpc.CreatePostResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.postUsecase.CreatePost(ctx, &dto.CreatePostRequest{
		Title: req.Title,
		Body:  req.Body,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.CreatePostResponse{
		Post: toPost(resp.Post),
	}, nil
}

func (s *Service) GetPost(ctx context.Context, req *postgrpc.GetPostRequest) (*postgrpc.GetPostResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.postUsecase.GetPost(ctx, &dto.GetPostRequest{
		ID: req.Id,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.GetPostResponse{
		Post: toPost(resp.Post),
	}, nil
}

func (s *Service) BatchGetPosts(ctx context.Context, req *postgrpc.BatchGetPostsRequest) (*postgrpc.BatchGetPostsResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	resp, err := s.postUsecase.BatchGetPosts(ctx, &dto.BatchGetPostsRequest{
		IDs: req.Ids,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.BatchGetPostsResponse{
		Posts: toPosts(resp.Posts),
	}, nil
}

func (s *Service) UpdatePost(ctx context.Context, req *postgrpc.UpdatePostRequest) (*postgrpc.UpdatePostResponse, error) {
	if req == nil || req.Post == nil {
		return nil, errcode.NewInvalidArgument("request and post are required")
	}

	resp, err := s.postUsecase.UpdatePost(ctx, &dto.UpdatePostRequest{
		ID:    req.Post.Id,
		Title: req.Post.Title,
		Body:  req.Post.Body,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.UpdatePostResponse{
		Post: toPost(resp.Post),
	}, nil
}

func (s *Service) DeletePost(ctx context.Context, req *postgrpc.DeletePostRequest) (*postgrpc.DeletePostResponse, error) {
	if req == nil {
		return nil, errcode.NewInvalidArgument("request is required")
	}

	if err := s.postUsecase.DeletePost(ctx, &dto.DeletePostRequest{
		ID: req.Id,
	}); err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.DeletePostResponse{}, nil
}

func (s *Service) ListPosts(ctx context.Context, req *postgrpc.ListPostsRequest) (*postgrpc.ListPostsResponse, error) {
	if req == nil {
		req = &postgrpc.ListPostsRequest{}
	}

	resp, err := s.postUsecase.ListPosts(ctx, &dto.ListPostsRequest{
		PageSize:  int(req.PageSize),
		PageToken: req.PageToken,
		Filter:    req.Filter,
		OrderBy:   req.OrderBy,
	})
	if err != nil {
		return nil, errcode.New(err)
	}

	return &postgrpc.ListPostsResponse{
		Posts: toPosts(resp.Posts),
	}, nil
}

func toPost(post *dto.PostDTO) *postgrpc.Post {
	if post == nil {
		return nil
	}
	return &postgrpc.Post{
		Id:    post.ID,
		Title: post.Title,
		Body:  post.Body,
	}
}

func toPosts(posts []*dto.PostDTO) []*postgrpc.Post {
	grpcPosts := make([]*postgrpc.Post, len(posts))
	for i, post := range posts {
		grpcPosts[i] = toPost(post)
	}
	return grpcPosts
}
