package resolver

import (
	"context"
	"fmt"

	"github.com/kajirita2002/sns/go/services/bff/graph/generated"
	"github.com/kajirita2002/sns/go/services/bff/interface/resolver/dto"
)

func (r *mutationResolver) CreateUser(ctx context.Context, input dto.CreateUserInput) (*dto.UserPayload, error) {
	panic(fmt.Errorf("not implemented: CreateUser - createUser"))
}

func (r *mutationResolver) UpdateUser(ctx context.Context, id string, input dto.UpdateUserInput) (*dto.UserPayload, error) {
	panic(fmt.Errorf("not implemented: UpdateUser - updateUser"))
}

func (r *mutationResolver) DeleteUser(ctx context.Context, id string) (*dto.DeletePayload, error) {
	panic(fmt.Errorf("not implemented: DeleteUser - deleteUser"))
}

func (r *mutationResolver) CreatePost(ctx context.Context, input dto.CreatePostInput) (*dto.PostPayload, error) {
	panic(fmt.Errorf("not implemented: CreatePost - createPost"))
}

func (r *mutationResolver) UpdatePost(ctx context.Context, id string, input dto.UpdatePostInput) (*dto.PostPayload, error) {
	panic(fmt.Errorf("not implemented: UpdatePost - updatePost"))
}

func (r *mutationResolver) DeletePost(ctx context.Context, id string) (*dto.DeletePayload, error) {
	panic(fmt.Errorf("not implemented: DeletePost - deletePost"))
}

func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }

type mutationResolver struct{ *Resolver }
