package dto

type ResetPasswordRequest struct {
	Token                string `json:"token" minLength:"1" maxLength:"255" doc:"Token from the password reset email"`
	Password             string `json:"password" minLength:"8" maxLength:"128"`
	PasswordConfirmation string `json:"password_confirmation" maxLength:"128" doc:"Must equal password"`
}
