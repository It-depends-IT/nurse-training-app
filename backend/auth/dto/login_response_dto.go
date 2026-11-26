package dto

import "time"

type LoginResponse struct {
	TwoFactorRequired bool            `json:"two_factor_required" doc:"Credentials were valid, but a TOTP code is needed. Send it with challenge_token to /login/2fa."`
	ChallengeToken    string          `json:"challenge_token,omitempty" doc:"Short-lived token for /login/2fa, set when two_factor_required is true"`
	User              *CurrentUserDto `json:"user,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	Token             string          `json:"token,omitempty" doc:"JWT, to send as a bearer token in the Authorization header"`
}
