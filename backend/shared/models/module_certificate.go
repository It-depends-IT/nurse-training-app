package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ModuleCertificate struct {
	UUID       uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	UserUUID   uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_module_certificates_current,where:renewed_at IS NULL" json:"user_uuid"`
	ModuleUUID uuid.UUID  `gorm:"type:uuid;not null;uniqueIndex:idx_module_certificates_current,where:renewed_at IS NULL" json:"module_uuid"`
	IssuedAt   time.Time  `gorm:"type:timestamp;not null;default:now()" json:"issued_at"`
	ExpiresAt  *time.Time `gorm:"type:timestamp;index:idx_module_certificates_expiring,where:renewed_at IS NULL" json:"expires_at" doc:"When the certificate stops being valid. The user then has to do the cases of the module again for a new one. Fixed when it is issued, so later changes to the module don't move it. Null when it doesn't expire."`
	RenewedAt  *time.Time `gorm:"type:timestamp" json:"renewed_at" doc:"When a new certificate replaced this expired one. Null for the current certificate."`
	AssetUUID  *uuid.UUID `gorm:"type:uuid" json:"asset_uuid" doc:"The stored PDF. Null until the certificate has been generated."`
	SentAt     *time.Time `gorm:"type:timestamp" json:"sent_at" doc:"When the certificate was emailed to the user"`
	QueuedAt   *time.Time `gorm:"type:timestamp;index:idx_module_certificates_pending,where:sent_at IS NULL" json:"-"`

	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	User   *User   `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Module *Module `gorm:"foreignKey:ModuleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"module,omitempty"`
	Asset  *Asset  `gorm:"foreignKey:AssetUUID;references:UUID;constraint:OnDelete:SET NULL" json:"asset,omitempty"`
}

func (ModuleCertificate) TableName() string { return "module_certificates" }
