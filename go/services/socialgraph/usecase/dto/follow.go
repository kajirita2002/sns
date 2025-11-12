package dto

type FollowUserRequest struct {
	ActorID  string
	TargetID string
}

type FollowUserResponse struct{}

type UnfollowUserRequest struct {
	ActorID  string
	TargetID string
}

type UnfollowUserResponse struct{}

type FollowerPage struct {
	Followers  []*Follower
	NextCursor string
}

type FolloweePage struct {
	Followees  []*Followee
	NextCursor string
}

type Follower struct {
	UserID    string
	Username  string
	Bio       string
	Email     string
	CreatedAt int64

	IsFollowing bool
	IsFollowed  bool

	FlowerCount  int32
	FlowingCount int32
}

type Followee struct {
	UserID    string
	Username  string
	Bio       string
	Email     string
	CreatedAt int64

	IsFollowing bool
	IsFollowed  bool

	FlowerCount  int32
	FlowingCount int32
}

type GetFollowerPageRequest struct {
	UserID   string
	ViewerID string
	Cursor   string
	PageSize int32
	OrderBy  string
}

type GetFollowerPageResponse struct {
	FollowerPage *FollowerPage
}

type GetFolloweePageRequest struct {
	UserID   string
	ViewerID string
	Cursor   string
	PageSize int32
	OrderBy  string
}

type GetFolloweePageResponse struct {
	FolloweePage *FolloweePage
}
