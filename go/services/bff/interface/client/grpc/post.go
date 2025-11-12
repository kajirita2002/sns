package grpc

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/go/services/bff/domain/repository"
	"github.com/kajirita2002/sns/go/services/bff/interface/client/grpc/mapper"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

type ListPostsParams struct {
	Limit  int32
	Offset int32
}

var _ repository.PostRepository = (*PostService)(nil)

type PostService struct {
	client postgrpc.PostServiceClient
}

func NewPostServiceClient(
	client postgrpc.PostServiceClient,
) repository.PostRepository {
	return &PostService{
		client: client,
	}
}

func (p *PostService) Get(ctx context.Context, id string) (*model.Post, error) {
	resp, err := p.client.GetPost(ctx, &postgrpc.GetPostRequest{Id: id})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPost(resp.Post), nil
}

func (p *PostService) BatchGet(ctx context.Context, ids []string) (model.Posts, error) {
	resp, err := p.client.BatchGetPosts(ctx, &postgrpc.BatchGetPostsRequest{Ids: ids})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPosts(resp.Posts), nil
}

func (p *PostService) Create(ctx context.Context, post *model.Post) (*model.Post, error) {
	resp, err := p.client.CreatePost(ctx, &postgrpc.CreatePostRequest{Title: post.Title, Body: post.Body})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPost(resp.Post), nil
}

func (p *PostService) Update(ctx context.Context, post *model.Post) (*model.Post, error) {
	resp, err := p.client.UpdatePost(ctx, &postgrpc.UpdatePostRequest{Post: mapper.ToPostDTO(post)})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPost(resp.Post), nil
}

func (p *PostService) Delete(ctx context.Context, id string) error {
	_, err := p.client.DeletePost(ctx, &postgrpc.DeletePostRequest{Id: id})
	if err != nil {
		return errcode.New(err)
	}
	return nil
}

func (p *PostService) List(ctx context.Context, params *ListPostsParams) (model.PostConnection, error) {
	resp, err := p.client.ListPosts(ctx, &postgrpc.ListPostsRequest{Limit: params.Limit, Offset: params.Offset})
	if err != nil {
		return nil, errcode.New(err)
	}
	return mapper.ToPostConnection(resp.Posts), nil
}
