package models

import (
	"time"

	"github.com/google/uuid"
)

type Passkey struct {
	UUID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	UserUUID     uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_uuid"`
	Name         string     `gorm:"type:varchar(255);not null" json:"name"`
	CredentialID []byte     `gorm:"type:bytea;not null;uniqueIndex" json:"-"`
	CreatedAt    time.Time  `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	LastUsed     *time.Time `gorm:"type:timestamp" json:"last_used"`

	Credential []byte `gorm:"type:jsonb;not null" json:"-"`

	User *User `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

func (Passkey) TableName() string { return "passkeys" }
