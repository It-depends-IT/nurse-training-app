package dto

type BeginPasskeyRegistrationRequest struct {
	Password string `json:"password" maxLength:"128" doc:"The user's current password"`
	Code     string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}
