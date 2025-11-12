package query

import (
	"context"

	"github.com/kajirita2002/sns/go/services/user/usecase/readmodel"
)

type UserReader interface {
	Get(ctx context.Context, id string) (*readmodel.User, error)
	BatchGet(ctx context.Context, ids []string) (readmodel.Users, error)
	List(ctx context.Context, params *ListUsersParams) (readmodel.Users, error)
}

type ListUsersParams struct {
	PageSize  int
	PageToken string
	Filter    string
	OrderBy   string
}

type UserProfileReader interface {
	Get(ctx context.Context, id string) (*readmodel.UserProfile, error)
}
