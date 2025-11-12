package model

type FollowerPage struct {
	Followers Followers
	NextCursor string
}

type Follower struct {
	UserID       string
	Username    string
	Bio         string
}	

type Followers []*Follower