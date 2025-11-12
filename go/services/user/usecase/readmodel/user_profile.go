package readmodel

type UserProfile struct {
	UserID        string
	Username  string
	Bio       string
	Email     string
	CreatedAt int64
	UpdatedAt int64

	FlowerCount  int32
	FlowingCount int32
}

type UserProfiles []*UserProfile