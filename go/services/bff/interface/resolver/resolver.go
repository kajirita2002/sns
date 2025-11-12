package resolver

import "github.com/kajirita2002/sns/go/services/bff/usecase"

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

type Resolver struct{
	userUsecase usecase.UserUsecase
	postUsecase usecase.PostUsecase
}

func NewResolver(userUsecase usecase.UserUsecase, postUsecase usecase.PostUsecase) *Resolver {
	return &Resolver{
		userUsecase: userUsecase,
		postUsecase: postUsecase,
	}
}