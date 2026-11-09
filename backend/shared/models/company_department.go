package models

import "github.com/google/uuid"

type CompanyDepartment struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	Name        *string   `gorm:"type:varchar(255)" json:"name"`
	Description *string   `gorm:"type:text" json:"description"`
	CompanyUUID uuid.UUID `gorm:"type:uuid;not null" json:"company_uuid"`

	Company *Company `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
}

func (CompanyDepartment) TableName() string { return "company_departments" }
