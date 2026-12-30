package dto

import (
	"net/http"
	"time"
)

type LoginResponse struct {
	TwoFactorRequired bool            `json:"two_factor_required" doc:"Credentials were valid, but a TOTP code is needed. Send it with challenge_token to /login/2fa."`
	ChallengeToken    string          `json:"challenge_token,omitempty" doc:"Short-lived token for /login/2fa, set when two_factor_required is true"`
	User              *CurrentUserDto `json:"user,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty" doc:"When the session cookie expires"`
}

type LoginOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"The HttpOnly session cookie, set once the user is logged in"`
	Body      LoginResponse
}

type LogoutOutput struct {
	SetCookie []http.Cookie `header:"Set-Cookie" doc:"Deletes the session cookie"`
}
