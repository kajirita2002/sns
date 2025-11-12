package dto

type UserProfile struct {
	UserID        string
	Username  string
	Email     string
	Bio       string
	CreatedAt int64
	UpdatedAt int64

	FlowerCount  int32
	FlowingCount int32
}

type UserProfiles []*UserProfile
