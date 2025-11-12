package dataloader

import (
	"context"
	"fmt"
	"time"

	"github.com/graph-gophers/dataloader/v7"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	postpb "github.com/kajirita2002/sns/protogo/post/v1"
	userpb "github.com/kajirita2002/sns/protogo/user/v1"
)

// LoaderFactory creates and manages DataLoaders
type LoaderFactory struct {
	userClient userpb.UserServiceClient
	postClient postpb.PostServiceClient
}

// NewLoaderFactory creates a new loader factory
func NewLoaderFactory(
	userClient userpb.UserServiceClient,
	postClient postpb.PostServiceClient,
) *LoaderFactory {
	return &LoaderFactory{
		userClient: userClient,
		postClient: postClient,
	}
}

// Loaders contains all DataLoader instances
type Loaders struct {
	UserByID      *dataloader.Loader[string, *model.User]
	PostByID      *dataloader.Loader[string, *model.Post]
	PostsByUserID *dataloader.Loader[string, []*model.Post]
	CommentByID   *dataloader.Loader[string, *model.Comment]
}

// NewLoaders creates new DataLoader instances for a request
func (f *LoaderFactory) NewLoaders() *Loaders {
	return &Loaders{
		UserByID: dataloader.NewBatchedLoader(
			f.batchGetUsers,
			dataloader.WithBatchCapacity[string, *model.User](100),
			dataloader.WithWait[string, *model.User](10*time.Millisecond),
			dataloader.WithCache(&dataloader.InMemoryCache[string, *model.User]{}),
		),
		PostByID: dataloader.NewBatchedLoader(
			f.batchGetPosts,
			dataloader.WithBatchCapacity[string, *model.Post](100),
			dataloader.WithWait[string, *model.Post](10*time.Millisecond),
			dataloader.WithCache(&dataloader.InMemoryCache[string, *model.Post]{}),
		),
		PostsByUserID: dataloader.NewBatchedLoader(
			f.batchGetPostsByUserID,
			dataloader.WithBatchCapacity[string, []*model.Post](50),
			dataloader.WithWait[string, []*model.Post](10*time.Millisecond),
			dataloader.WithCache(&dataloader.InMemoryCache[string, []*model.Post]{}),
		),
		CommentByID: dataloader.NewBatchedLoader(
			f.batchGetComments,
			dataloader.WithBatchCapacity[string, *model.Comment](100),
			dataloader.WithWait[string, *model.Comment](10*time.Millisecond),
			dataloader.WithCache(&dataloader.InMemoryCache[string, *model.Comment]{}),
		),
	}
}

// batchGetUsers fetches multiple users by their IDs
func (f *LoaderFactory) batchGetUsers(ctx context.Context, ids []string) []*dataloader.Result[*model.User] {
	results := make([]*dataloader.Result[*model.User], len(ids))

	// Use FieldMask to only fetch required fields
	fieldMask := &fieldmaskpb.FieldMask{
		Paths: []string{"id", "username", "email", "first_name", "last_name", "avatar_url", "bio", "status", "role", "created_at", "updated_at"},
	}

	// Call BatchGetUsers RPC
	resp, err := f.userClient.BatchGetUsers(ctx, &userpb.BatchGetUsersRequest{
		Ids:      ids,
		ReadMask: fieldMask,
	})

	if err != nil {
		// Return error for all keys
		for i := range results {
			results[i] = &dataloader.Result[*model.User]{Error: err}
		}
		return results
	}

	// Create a map for quick lookup
	userMap := make(map[string]*model.User)
	for _, pbUser := range resp.Users {
		userMap[pbUser.Id] = pbUserToModel(pbUser)
	}

	// Map results back to the original order
	for i, id := range ids {
		if user, ok := userMap[id]; ok {
			results[i] = &dataloader.Result[*model.User]{Data: user}
		} else {
			results[i] = &dataloader.Result[*model.User]{Error: fmt.Errorf("user not found: %s", id)}
		}
	}

	return results
}

// batchGetPosts fetches multiple posts by their IDs
func (f *LoaderFactory) batchGetPosts(ctx context.Context, ids []string) []*dataloader.Result[*model.Post] {
	results := make([]*dataloader.Result[*model.Post], len(ids))

	// Use FieldMask to only fetch required fields
	fieldMask := &fieldmaskpb.FieldMask{
		Paths: []string{"id", "title", "content", "excerpt", "cover_image_url", "status", "author_id", "created_at", "updated_at", "published_at"},
	}

	// Call BatchGetPosts RPC
	resp, err := f.postClient.BatchGetPosts(ctx, &postpb.BatchGetPostsRequest{
		Ids:      ids,
		ReadMask: fieldMask,
	})

	if err != nil {
		for i := range results {
			results[i] = &dataloader.Result[*model.Post]{Error: err}
		}
		return results
	}

	// Create a map for quick lookup
	postMap := make(map[string]*model.Post)
	for _, pbPost := range resp.Posts {
		postMap[pbPost.Id] = pbPostToModel(pbPost)
	}

	// Map results back to the original order
	for i, id := range ids {
		if post, ok := postMap[id]; ok {
			results[i] = &dataloader.Result[*model.Post]{Data: post}
		} else {
			results[i] = &dataloader.Result[*model.Post]{Error: fmt.Errorf("post not found: %s", id)}
		}
	}

	return results
}

// batchGetPostsByUserID fetches posts for multiple user IDs
func (f *LoaderFactory) batchGetPostsByUserID(ctx context.Context, userIDs []string) []*dataloader.Result[[]*model.Post] {
	results := make([]*dataloader.Result[[]*model.Post], len(userIDs))

	// For each user ID, fetch their posts
	// In production, this should be optimized with a batch RPC
	for i, userID := range userIDs {
		resp, err := f.postClient.ListPosts(ctx, &postpb.ListPostsRequest{
			UserId:   userID,
			PageSize: 100, // Fetch up to 100 posts per user
		})

		if err != nil {
			results[i] = &dataloader.Result[[]*model.Post]{Error: err}
			continue
		}

		posts := make([]*model.Post, len(resp.Posts))
		for j, pbPost := range resp.Posts {
			posts[j] = pbPostToModel(pbPost)
		}

		results[i] = &dataloader.Result[[]*model.Post]{Data: posts}
	}

	return results
}

// batchGetComments fetches multiple comments by their IDs
func (f *LoaderFactory) batchGetComments(ctx context.Context, ids []string) []*dataloader.Result[*model.Comment] {
	results := make([]*dataloader.Result[*model.Comment], len(ids))

	// Placeholder implementation - should call actual RPC
	for i := range results {
		results[i] = &dataloader.Result[*model.Comment]{
			Error: fmt.Errorf("comment service not implemented"),
		}
	}

	return results
}

// Context key for loaders
type contextKey string

const loadersKey contextKey = "loaders"

// GetLoaders retrieves the loaders from context
func GetLoaders(ctx context.Context) *Loaders {
	if v := ctx.Value(loadersKey); v != nil {
		return v.(*Loaders)
	}
	return nil
}

// WithLoaders adds loaders to the context
func WithLoaders(ctx context.Context, loaders *Loaders) context.Context {
	return context.WithValue(ctx, loadersKey, loaders)
}

// Converter functions (should be in a separate mapper package in production)

func pbUserToModel(pb *userpb.User) *model.User {
	if pb == nil {
		return nil
	}

	user := &model.User{
		ID:        pb.Id,
		Username:  pb.Username,
		Email:     pb.Email,
		FirstName: pb.FirstName,
		LastName:  pb.LastName,
		Status:    pb.Status.String(),
		Role:      pb.Role.String(),
		CreatedAt: pb.CreatedAt.AsTime(),
		UpdatedAt: pb.UpdatedAt.AsTime(),
	}

	if pb.AvatarUrl != "" {
		user.AvatarURL = &pb.AvatarUrl
	}
	if pb.Bio != "" {
		user.Bio = &pb.Bio
	}

	return user
}

func pbPostToModel(pb *postpb.Post) *model.Post {
	if pb == nil {
		return nil
	}

	post := &model.Post{
		ID:        pb.Id,
		Title:     pb.Title,
		Content:   pb.Content,
		Status:    pb.Status.String(),
		AuthorID:  pb.AuthorId,
		CreatedAt: pb.CreatedAt.AsTime(),
		UpdatedAt: pb.UpdatedAt.AsTime(),
	}

	if pb.Excerpt != "" {
		post.Excerpt = &pb.Excerpt
	}
	if pb.CoverImageUrl != "" {
		post.CoverImageURL = &pb.CoverImageUrl
	}
	if pb.PublishedAt != nil {
		t := pb.PublishedAt.AsTime()
		post.PublishedAt = &t
	}

	return post
}
