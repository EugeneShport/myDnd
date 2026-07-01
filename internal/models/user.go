package models

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Code     string `json:"code"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

type LoginRequest struct {
	Code string `json:"code"`
}

type CreateUserRequest struct {
	Username string `json:"username"`
}

type DeleteUserRequest struct {
	ID int `json:"id"`
}
