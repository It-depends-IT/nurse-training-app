package models

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
)

type Token struct {
	UUID        uuid.UUID         `gorm:"type:uuid;primaryKey" json:"uuid" doc:"The jti claim of the JWT"`
	UserUUID    uuid.UUID         `gorm:"type:uuid;not null;index:idx_tokens_user;index:idx_tokens_user_active,priority:1,where:revoked_at IS NULL" json:"user_uuid"`
	LoginMethod enums.LoginMethod `gorm:"type:login_method;not null" json:"login_method"`
	IPAddress   *string           `gorm:"type:varchar(45)" json:"ip_address" doc:"Client IP address the token was issued to"`
	UserAgent   *string           `gorm:"type:varchar(512)" json:"user_agent" doc:"User-Agent header of the request the token was issued for"`
	CreatedAt   time.Time         `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	ExpiresAt   time.Time         `gorm:"type:timestamp;not null;index:idx_tokens_expires_at;index:idx_tokens_user_active,priority:2" json:"expires_at"`
	RevokedAt   *time.Time        `gorm:"type:timestamp" json:"revoked_at" doc:"When the token was logged out or ended by a password reset"`

	User *User `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

func (Token) TableName() string { return "tokens" }
