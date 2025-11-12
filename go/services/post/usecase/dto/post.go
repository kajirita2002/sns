package dto

type PostDTO struct {
	ID        string
	Title     string
	Body      string
	CreatedAt int64
	UpdatedAt int64
}

type CreatePostRequest struct {
	Title    string
	Body     string
	AuthorID string
}

type CreatePostResponse struct {
	Post *PostDTO
}

type GetPostRequest struct {
	ID string
}

type GetPostResponse struct {
	Post *PostDTO
}

type BatchGetPostsRequest struct {
	IDs []string
}

type BatchGetPostsResponse struct {
	Posts []*PostDTO
}

type UpdatePostRequest struct {
	ID    string
	Title string
	Body  string
}

type UpdatePostResponse struct {
	Post *PostDTO
}

type DeletePostRequest struct {
	ID string
}

type DeletePostResponse struct {
	Success bool
}

type ListPostsRequest struct {
	PageSize  int
	PageToken string
	Filter    string
	OrderBy   string
}

type ListPostsResponse struct {
	Posts []*PostDTO
}
