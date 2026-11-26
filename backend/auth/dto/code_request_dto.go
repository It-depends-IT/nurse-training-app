package dto

type CodeRequest struct {
	Code string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}
