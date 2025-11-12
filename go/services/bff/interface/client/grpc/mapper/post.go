package mapper

import (
	"github.com/samber/lo"

	"github.com/kajirita2002/sns/go/services/bff/domain/model"
	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

func ToPost(post *postgrpc.Post) *model.Post {
	return &model.Post{
		ID: post.Id,
	}
}

func ToPosts(posts []*postgrpc.Post) model.Posts {
	return lo.Map(posts, func(post *postgrpc.Post, _ int) *model.Post {
		return ToPost(post)
	})
}

func ToPostDTO(post *model.Post) *postgrpc.Post {
	return &postgrpc.Post{
		Id: post.ID,
	}
}

func ToPostDTOs(posts model.Posts) []*postgrpc.Post {
	return lo.Map(posts, func(post *model.Post, _ int) *postgrpc.Post {
		return ToPostDTO(post)
	})
}

func ToPostConnection(posts []*postgrpc.Post) model.PostConnection {
	return model.PostConnection{
		Edges: lo.Map(posts, func(post *postgrpc.Post, _ int) *model.PostEdge {
			return &model.PostEdge{
				Node:   ToPost(post),
				Cursor: post.Cursor,
			}
		}),
		PageInfo: &model.PageInfo{
			HasNextPage:     posts[len(posts)-1].Cursor != "",
			HasPreviousPage: false,
			StartCursor:     lo.First(posts).Cursor,
			EndCursor:       lo.Last(posts).Cursor,
		},
		TotalCount: len(posts),
	}
}
