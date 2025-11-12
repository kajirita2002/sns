package dto

type User struct {
	ID        string
	Username  string
	Email     string
	Bio       string
	CreatedAt int64
	UpdatedAt int64
}

type CreateUserRequest struct {
	Username string
	Email    string
	Bio      string
}

type CreateUserResponse struct {
	User *User
}

type GetUserRequest struct {
	ID string
}

type GetUserResponse struct {
	User *User
}

type BatchGetUsersRequest struct {
	IDs []string
}

type BatchGetUsersResponse struct {
	Users []*User
}

type ListUsersRequest struct {
	PageSize  int
	PageToken string
	Filter    string
	OrderBy   string
}

type ListUsersResponse struct {
	Users []*User
}

type UpdateUserRequest struct {
	ID       string
	Username string
	Email    string
	Bio      string
}

type UpdateUserResponse struct {
	User *User
}

type DeleteUserRequest struct {
	ID string
}

type DeleteUserResponse struct{}
