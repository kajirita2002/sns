package resolver

import (
	"context"
	"fmt"

	"github.com/kajirita2002/sns/go/services/bff/graph/generated"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver/dto"
)

func (r *userResolver) Posts(ctx context.Context, obj *dto.User, status *dto.PostStatus, first *int, after *string, before *string, last *int, orderBy *dto.PostOrder) (*dto.PostConnection, error) {
	
}

func (r *userResolver) Followers(ctx context.Context, obj *dto.User, first *int, after *string, before *string, last *int) (*dto.UserConnection, error) {
	panic(fmt.Errorf("not implemented: Followers - followers"))
}

func (r *userResolver) Following(ctx context.Context, obj *dto.User, first *int, after *string, before *string, last *int) (*dto.UserConnection, error) {
	panic(fmt.Errorf("not implemented: Following - following"))
}

func (r *userResolver) PostsCount(ctx context.Context, obj *dto.User) (int, error) {
	panic(fmt.Errorf("not implemented: PostsCount - postsCount"))
}

func (r *userResolver) FollowersCount(ctx context.Context, obj *dto.User) (int, error) {
	panic(fmt.Errorf("not implemented: FollowersCount - followersCount"))
}

func (r *userResolver) FollowingCount(ctx context.Context, obj *dto.User) (int, error) {
	panic(fmt.Errorf("not implemented: FollowingCount - followingCount"))
}

func (r *userResolver) IsFollowing(ctx context.Context, obj *dto.User) (bool, error) {
	panic(fmt.Errorf("not implemented: IsFollowing - isFollowing"))
}

func (r *userResolver) IsFollowedBy(ctx context.Context, obj *dto.User) (bool, error) {
	panic(fmt.Errorf("not implemented: IsFollowedBy - isFollowedBy"))
}

func (r *Resolver) User() generated.UserResolver { return &userResolver{r} }

type userResolver struct{ *Resolver }
