package models

import (
	"time"

	"github.com/google/uuid"
)

type RevokedToken struct {
	JTI       uuid.UUID `gorm:"column:jti;type:uuid;primaryKey" json:"jti"`
	ExpiresAt time.Time `gorm:"type:timestamp;not null;index" json:"expires_at"`
}

func (RevokedToken) TableName() string { return "revoked_tokens" }
