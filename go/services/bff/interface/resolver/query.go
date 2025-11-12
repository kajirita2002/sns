package resolver

import (
	"context"
	"fmt"

	"github.com/kajirita2002/sns/go/services/bff/graph/generated"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver/dto"
)

func (r *queryResolver) Me(ctx context.Context) (*dto.User, error) {
	panic(fmt.Errorf("not implemented: Me - me"))
}

func (r *queryResolver) User(ctx context.Context, id string) (*dto.User, error) {
	
}

func (r *queryResolver) Users(ctx context.Context, first *int, after *string, before *string, last *int) (*dto.UserConnection, error) {
	panic(fmt.Errorf("not implemented: Users - users"))
}

func (r *queryResolver) Post(ctx context.Context, id string) (*dto.Post, error) {
	panic(fmt.Errorf("not implemented: Post - post"))
}

func (r *queryResolver) Posts(ctx context.Context, userID *string, status *dto.PostStatus, first *int, after *string, before *string, last *int, orderBy *dto.PostOrder) (*dto.PostConnection, error) {
	panic(fmt.Errorf("not implemented: Posts - posts"))
}

func (r *Resolver) Query() generated.QueryResolver { return &queryResolver{r} }

type queryResolver struct{ *Resolver }
