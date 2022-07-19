package users

type NewUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     Role   `json:"role"`
}

type UpdateUserRequest struct {
	Password *string `json:"password"`
	Role     *Role   `json:"role"`
}
