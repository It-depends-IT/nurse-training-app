package models

import (
	"time"

	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type User struct {
	UUID        uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	NameFirst   *string          `gorm:"type:varchar(255)" json:"name_first"`
	NameLast    *string          `gorm:"type:varchar(255)" json:"name_last"`
	Email       string           `gorm:"type:varchar(255);not null;uniqueIndex" json:"email"`
	Status      enums.UserStatus `gorm:"type:user_status;not null" json:"status"`
	CompanyUUID uuid.UUID        `gorm:"type:uuid;not null" json:"company_uuid"`
	Created     time.Time        `gorm:"type:timestamp;not null;default:now()" json:"created"`

	// Credentials are managed by the auth service and never serialized.
	PasswordHash *string `gorm:"type:varchar(255)" json:"-"`
	TOTPSecret   *string `gorm:"column:totp_secret;type:varchar(255)" json:"-"`
	TOTPEnabled  bool    `gorm:"column:totp_enabled;not null;default:false" json:"totp_enabled"`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (User) TableName() string { return "users" }
