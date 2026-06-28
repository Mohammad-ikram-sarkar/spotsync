package dto

type AuthResponse struct {
	Token string    `json:"token"`
	User  UserShort `json:"user"`
}

type UserShort struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
