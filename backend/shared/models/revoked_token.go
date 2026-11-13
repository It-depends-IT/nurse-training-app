package models

import (
	"time"

	"github.com/google/uuid"
)

// RevokedToken is a JWT that was logged out before it expired. Rows can be
// removed once ExpiresAt has passed, as the token is rejected anyway.
type RevokedToken struct {
	JTI       uuid.UUID `gorm:"column:jti;type:uuid;primaryKey" json:"jti"`
	ExpiresAt time.Time `gorm:"type:timestamp;not null;index" json:"expires_at"`
}

func (RevokedToken) TableName() string { return "revoked_tokens" }
