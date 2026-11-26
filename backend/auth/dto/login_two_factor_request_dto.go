package dto

type LoginTwoFactorRequest struct {
	ChallengeToken string `json:"challenge_token" doc:"challenge_token from /login"`
	Code           string `json:"code" pattern:"^[0-9]{6}$" doc:"Current TOTP code"`
}
