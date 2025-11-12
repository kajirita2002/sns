package grpc

import (
	"context"
	"testing"

	"github.com/kajirita2002/sns/protogo/post/postgrpc"
)

func TestCreatePost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		req  *postgrpc.CreatePostRequest
		want *postgrpc.CreatePostResponse
	}{
		{
			name: "success",
			req: &postgrpc.CreatePostRequest{
				Title: "タイトル",
				Body:  "本文",
			},
			want: &postgrpc.CreatePostResponse{
				Post: &postgrpc.Post{
					Title: "タイトル",
					Body:  "本文",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			service := NewService(nil)
			got, err := service.CreatePost(context.Background(), tt.req)
			if err != nil {
				t.Fatalf("CreatePost error: %v", err)
			}
		})
	}
}
