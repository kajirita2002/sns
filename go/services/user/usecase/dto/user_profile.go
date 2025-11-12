package dto

type GetUserProfileRequest struct {
	UserID string
}

type GetUserProfileResponse struct {
	UserProfile *UserProfile
}

type UserProfile struct {
	UserID       string
	Username     string
	Bio          string
	Email        string
	CreatedAt    int64
	UpdatedAt    int64
	FlowerCount  int32
	FlowingCount int32
}
