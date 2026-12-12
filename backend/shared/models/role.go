package models

import (
	"time"

	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type Role struct {
	UUID        uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CompanyUUID *uuid.UUID     `gorm:"type:uuid;uniqueIndex:idx_roles_company_name" json:"company_uuid"`
	Name        string         `gorm:"type:varchar(255);not null;uniqueIndex:idx_roles_company_name" json:"name"`
	Description *string        `gorm:"type:text" json:"description"`
	Type        enums.RoleType `gorm:"type:role_type;not null" json:"type"`
	IsDefault   bool           `gorm:"not null;default:false" json:"is_default"`

	CreatedAt time.Time `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`

	Company     *Company         `gorm:"foreignKey:CompanyUUID;references:UUID;constraint:OnDelete:CASCADE" json:"company,omitempty"`
	Permissions []RolePermission `gorm:"foreignKey:RoleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"permissions,omitempty"`
}

func (Role) TableName() string { return "roles" }
