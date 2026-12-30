package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyDepartment struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	Name        *string   `gorm:"type:varchar(255)" json:"name"`
	Description *string   `gorm:"type:text" json:"description"`
	CompanyUUID uuid.UUID `gorm:"type:uuid;not null;index:idx_company_departments_active_company,where:deleted_at IS NULL" json:"company_uuid"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (CompanyDepartment) TableName() string { return "company_departments" }
