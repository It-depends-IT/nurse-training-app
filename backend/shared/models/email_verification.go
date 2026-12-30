package models

import (
	"time"

	"github.com/google/uuid"
)

type EmailVerification struct {
	UUID      uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	UserUUID  uuid.UUID  `gorm:"type:uuid;not null;index:idx_email_verifications_user" json:"user_uuid"`
	TokenHash *string    `gorm:"type:varchar(64);uniqueIndex:idx_email_verifications_token_hash" json:"-" doc:"SHA-256 of the emailed token. Null until queue-worker has generated it."`
	Origin    *string    `gorm:"type:varchar(255)" json:"origin" doc:"Allowed frontend origin the verification was requested from, which the emailed link points to. Null when the request had no allowed origin; the email then only contains the token."`
	ExpiresAt time.Time  `gorm:"type:timestamp;not null" json:"expires_at"`
	UsedAt    *time.Time `gorm:"type:timestamp" json:"used_at" doc:"When the email address was verified with this token, or with another token of the same user"`
	SentAt    *time.Time `gorm:"type:timestamp" json:"sent_at" doc:"When the token was emailed to the user"`
	QueuedAt  *time.Time `gorm:"type:timestamp;index:idx_email_verifications_pending,where:sent_at IS NULL" json:"-"`
	CreatedAt time.Time  `gorm:"type:timestamp;not null;default:now()" json:"created_at"`

	User *User `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

func (EmailVerification) TableName() string { return "email_verifications" }
