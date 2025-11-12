package model

type FolloweePage struct {
	Followees Followees
	NextCursor string
}

type Followee struct {
	UserID       string
	Username    string
	Bio         string
}

type Followees []*Followee