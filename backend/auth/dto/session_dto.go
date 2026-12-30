package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
)

type SessionDto struct {
	UUID        uuid.UUID         `json:"uuid"`
	LoginMethod enums.LoginMethod `json:"login_method" doc:"Whether the user logged in with a password (with 2FA when enabled) or a passkey"`
	IPAddress   *string           `json:"ip_address" doc:"IP address the session was logged in from"`
	UserAgent   *string           `json:"user_agent" doc:"User-Agent of the browser or app that logged in"`
	CreatedAt   time.Time         `json:"created_at" doc:"When the user logged in"`
	ExpiresAt   time.Time         `json:"expires_at"`
	Current     bool              `json:"current" doc:"Whether this is the session of the token used for this request"`
}

func NewSessionDto(token models.Token, currentId uuid.UUID) SessionDto {
	return SessionDto{
		UUID:        token.UUID,
		LoginMethod: token.LoginMethod,
		IPAddress:   token.IPAddress,
		UserAgent:   token.UserAgent,
		CreatedAt:   token.CreatedAt,
		ExpiresAt:   token.ExpiresAt,
		Current:     token.UUID == currentId,
	}
}
