package mapper

import (
	"github.com/kajirita2002/sns/go/services/post/domain/model"
	"github.com/kajirita2002/sns/go/services/post/infrastructure/postgres/dto"
)

func ToPostDTO(post *model.Post) *dto.Post {
	return &dto.Post{
		ID:        post.GetID(),
		Title:     post.GetTitle(),
		Body:      post.GetBody(),
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}
}

func ToPostDTOs(posts model.Posts) dto.Posts {
	dtos := make(dto.Posts, len(posts))
	for i, post := range posts {
		dtos[i] = ToPostDTO(post)
	}
	return dtos
}

func ToPostModel(dto *dto.Post) *model.Post {
	return &model.Post{
		ID:        model.PostID(dto.ID),
		Title:     model.Title(dto.Title),
		Body:      model.Body(dto.Body),
		CreatedAt: dto.CreatedAt,
		UpdatedAt: dto.UpdatedAt,
	}
}

func ToPostModels(dtos dto.Posts) model.Posts {
	models := make(model.Posts, len(dtos))
	for i := range dtos {
		models[i] = ToPostModel(dtos[i])
	}
	return models
}
