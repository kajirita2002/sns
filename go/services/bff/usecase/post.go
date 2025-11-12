package usecase

import (
	"context"
	"fmt"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
)

// PostUsecase handles post-related business logic coordination
type PostUsecase interface {
	GetPost(ctx context.Context, id string) (*model.Post, error)
	ListPosts(ctx context.Context, userID string, status *model.PostStatus, first int32, after string) (*model.PostPage, error)
	CreatePost(ctx context.Context, input *model.Post) (*model.Post, error)
	UpdatePost(ctx context.Context, id string, input *model.Post) (*model.Post, error)
	DeletePost(ctx context.Context, id string) error
}

type postUsecaseImpl struct {
	postClient postpb.PostServiceClient
}

// NewPostUsecase creates a new post usecase
func NewPostUsecase(postClient postpb.PostServiceClient) PostUsecase {
	return &postUsecaseImpl{
		postClient: postClient,
	}
}

func (u *postUsecaseImpl) GetPost(ctx context.Context, id string) (*postpb.Post, error) {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	// Use FieldMask to only fetch required fields
	fieldMask := &fieldmaskpb.FieldMask{
		Paths: middleware.ExtractFieldMask(ctx, []string{
			"id", "title", "content", "excerpt", "cover_image_url",
			"status", "author_id", "created_at", "updated_at", "published_at",
		}),
	}

	resp, err := u.postClient.GetPost(ctx, &postpb.GetPostRequest{
		Id:       id,
		ReadMask: fieldMask,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return resp.Post, nil
}

func (u *postUsecaseImpl) ListPosts(ctx context.Context, userID string, status *postpb.PostStatus, first int32, after string) (*postpb.ListPostsResponse, error) {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	req := &postpb.ListPostsRequest{
		PageSize:  first,
		PageToken: after,
	}

	// Add filters if provided
	if userID != "" {
		req.UserId = userID
	}
	if status != nil {
		req.Status = *status
	}

	resp, err := u.postClient.ListPosts(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to list posts: %w", err)
	}

	return resp, nil
}

func (u *postUsecaseImpl) CreatePost(ctx context.Context, input *postpb.CreatePostRequest) (*postpb.Post, error) {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	// Get current user ID from context
	userID := middleware.GetUserID(ctx)
	if userID == "" {
		return nil, fmt.Errorf("user not authenticated")
	}
	input.AuthorId = userID

	resp, err := u.postClient.CreatePost(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return resp.Post, nil
}

func (u *postUsecaseImpl) UpdatePost(ctx context.Context, id string, input *postpb.UpdatePostRequest) (*postpb.Post, error) {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	// Set post ID in the request
	input.Id = id

	// Use FieldMask if not provided
	if input.UpdateMask == nil {
		input.UpdateMask = &fieldmaskpb.FieldMask{
			Paths: extractUpdatePaths(input),
		}
	}

	resp, err := u.postClient.UpdatePost(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	return resp.Post, nil
}

func (u *postUsecaseImpl) DeletePost(ctx context.Context, id string) error {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	_, err := u.postClient.DeletePost(ctx, &postpb.DeletePostRequest{
		Id: id,
	})
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	return nil
}

func (u *postUsecaseImpl) LikePost(ctx context.Context, postID string, userID string) error {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	_, err := u.postClient.LikePost(ctx, &postpb.LikePostRequest{
		PostId: postID,
		UserId: userID,
	})
	if err != nil {
		return fmt.Errorf("failed to like post: %w", err)
	}

	return nil
}

func (u *postUsecaseImpl) UnlikePost(ctx context.Context, postID string, userID string) error {
	// Prepare gRPC context with metadata
	ctx = middleware.PrepareGRPCContext(ctx)

	_, err := u.postClient.UnlikePost(ctx, &postpb.UnlikePostRequest{
		PostId: postID,
		UserId: userID,
	})
	if err != nil {
		return fmt.Errorf("failed to unlike post: %w", err)
	}

	return nil
}

// extractUpdatePaths extracts the fields that are being updated
func extractUpdatePaths(req *postpb.UpdatePostRequest) []string {
	var paths []string

	if req.Title != "" {
		paths = append(paths, "title")
	}
	if req.Content != "" {
		paths = append(paths, "content")
	}
	if req.Excerpt != "" {
		paths = append(paths, "excerpt")
	}
	if req.CoverImageUrl != "" {
		paths = append(paths, "cover_image_url")
	}
	if req.Status != postpb.PostStatus_POST_STATUS_UNSPECIFIED {
		paths = append(paths, "status")
	}
	if len(req.TagIds) > 0 {
		paths = append(paths, "tag_ids")
	}

	return paths
}
