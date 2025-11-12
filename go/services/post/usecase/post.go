package usecase

import (
	"context"

	"github.com/kajirita2002/sns/go/pkg/errcode"
	"github.com/kajirita2002/sns/go/services/post/domain/model"
	"github.com/kajirita2002/sns/go/services/post/domain/repository"
	"github.com/kajirita2002/sns/go/services/post/usecase/dto"
	"github.com/kajirita2002/sns/go/services/post/usecase/mapper"
)

var _ PostUsecase = (*PostUsecaseImpl)(nil)

// ページネーション設定値
const (
	defaultPageSize = 10
	maxPageSize     = 100
)

type PostUsecaseImpl struct {
	postRepository repository.PostRepository
}

func NewPostUsecase(postRepository repository.PostRepository) PostUsecase {
	return &PostUsecaseImpl{
		postRepository: postRepository,
	}
}

func (u *PostUsecaseImpl) CreatePost(ctx context.Context, req *dto.CreatePostRequest) (*dto.CreatePostResponse, error) {
	post, err := model.NewPost(req.Title, req.Body)
	if err != nil {
		return nil, errcode.New(err)
	}

	createdPost, err := u.postRepository.Create(ctx, post)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.CreatePostResponse{
		Post: mapper.ToPostDTO(createdPost),
	}, nil
}

func (u *PostUsecaseImpl) GetPost(ctx context.Context, req *dto.GetPostRequest) (*dto.GetPostResponse, error) {
	postID, err := model.NewPostID(req.ID)
	if err != nil {
		return nil, errcode.New(err)
	}

	post, err := u.postRepository.Get(ctx, postID)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.GetPostResponse{
		Post: mapper.ToPostDTO(post),
	}, nil
}

func (u *PostUsecaseImpl) BatchGetPosts(ctx context.Context, req *dto.BatchGetPostsRequest) (*dto.BatchGetPostsResponse, error) {
	postIDs, err := model.NewPostIDs(req.IDs)
	if err != nil {
		return nil, errcode.New(err)
	}

	posts, err := u.postRepository.BatchGet(ctx, postIDs)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.BatchGetPostsResponse{
		Posts: mapper.ToPostDTOs(posts),
	}, nil
}

func (u *PostUsecaseImpl) UpdatePost(ctx context.Context, req *dto.UpdatePostRequest) (*dto.UpdatePostResponse, error) {
	postID, err := model.NewPostID(req.ID)
	if err != nil {
		return nil, errcode.New(err)
	}

	post, err := u.postRepository.Get(ctx, postID)
	if err != nil {
		return nil, errcode.New(err)
	}

	updatedPost, err := post.Update(req.Title, req.Body)
	if err != nil {
		return nil, errcode.New(err)
	}

	updatedPost, err = u.postRepository.Update(ctx, updatedPost)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.UpdatePostResponse{
		Post: mapper.ToPostDTO(updatedPost),
	}, nil
}

func (u *PostUsecaseImpl) DeletePost(ctx context.Context, req *dto.DeletePostRequest) error {
	postID, err := model.NewPostID(req.ID)
	if err != nil {
		return errcode.New(err)
	}

	err = u.postRepository.Delete(ctx, postID)
	if err != nil {
		return errcode.New(err)
	}

	return nil
}

func (u *PostUsecaseImpl) ListPosts(ctx context.Context, req *dto.ListPostsRequest) (*dto.ListPostsResponse, error) {
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	orderBy := req.OrderBy
	filter := req.Filter
	params := repository.NewPostParamsBuilder().
		WithPageSize(pageSize).
		WithPageToken(req.PageToken).
		WithFilter(&repository.PostFilter{
			Title: filter.Title,
			Body: filter.Body,
		}).
		WithOrderBy(orderBy).
		Build()

	posts, err := u.postRepository.List(ctx, params)
	if err != nil {
		return nil, errcode.New(err)
	}

	return &dto.ListPostsResponse{
		Posts: mapper.ToPostDTOs(posts),
	}, nil
}
