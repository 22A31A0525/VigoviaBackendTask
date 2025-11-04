package models

type User struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserCreateResponse struct {
	Email  string
	Status string
}

type UserLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
