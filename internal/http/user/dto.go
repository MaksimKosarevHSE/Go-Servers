package user

type userResponse struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	ProfileVersion int64  `json:"profile_version"`
}

type userUpdateRequest struct {
	Name string `json:"name"`
}
