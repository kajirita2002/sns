package mapper

import (
	"github.com/kajirita2002/sns/go/services/post/domain/model"
	"github.com/kajirita2002/sns/go/services/post/usecase/dto"
)

// ToPostDTO converts domain model to DTO
func ToPostDTO(post *model.Post) *dto.PostDTO {
	if post == nil {
		return nil
	}
	return &dto.PostDTO{
		ID:        post.GetID(),
		Title:     post.GetTitle(),
		Body:      post.GetBody(),
		CreatedAt: post.CreatedAt,
		UpdatedAt: post.UpdatedAt,
	}
}

// ToPostDTOs converts slice of domain models to DTOs
func ToPostDTOs(posts model.Posts) []*dto.PostDTO {
	dtos := make([]*dto.PostDTO, len(posts))
	for i, post := range posts {
		dtos[i] = ToPostDTO(post)
	}
	return dtos
}
