package readmodel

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

type Followees []*Followee

type FolloweePage struct {
	Followees  []*Followee
	NextCursor string
}
