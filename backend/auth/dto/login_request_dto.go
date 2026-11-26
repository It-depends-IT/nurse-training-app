package dto

type LoginRequest struct {
	Email    string `json:"email" maxLength:"255"`
	Password string `json:"password" maxLength:"128"`
}
