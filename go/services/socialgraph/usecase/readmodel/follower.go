package readmodel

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

type Followers []*Follower

type FollowerPage struct {
	Followers  []*Follower
	NextCursor string
}
