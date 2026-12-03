package dto

type VerifyEmailRequest struct {
	Token string `json:"token" minLength:"1" maxLength:"255" doc:"Token from the verification email"`
}
