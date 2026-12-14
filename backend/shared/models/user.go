package models

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UUID        uuid.UUID        `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	NameFirst   *string          `gorm:"type:varchar(255)" json:"name_first"`
	NameLast    *string          `gorm:"type:varchar(255)" json:"name_last"`
	Email       string           `gorm:"type:varchar(255);not null;uniqueIndex:idx_users_active_email,where:deleted_at IS NULL" json:"email"`
	Status      enums.UserStatus `gorm:"type:user_status;not null" json:"status"`
	CompanyUUID uuid.UUID        `gorm:"type:uuid;not null;index:idx_users_company" json:"company_uuid"`
	CreatedAt   time.Time        `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time        `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`

	EmailVerifiedAt *time.Time `gorm:"type:timestamp" json:"email_verified_at" doc:"When the user proved they own the email address. Users can't log in before it is set."`

	PasswordHash      *string    `gorm:"type:varchar(255)" json:"-"`
	PasswordChangedAt *time.Time `gorm:"type:timestamp" json:"-"`
	TOTPSecret        *string    `gorm:"column:totp_secret;type:varchar(255)" json:"-"`
	TOTPEnabled       bool       `gorm:"column:totp_enabled;not null;default:false" json:"totp_enabled"`

	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (User) TableName() string { return "users" }
