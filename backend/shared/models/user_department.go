package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserDepartment struct {
	UserUUID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_uuid"`
	DepartmentUUID uuid.UUID `gorm:"type:uuid;primaryKey;index:idx_user_departments_department" json:"department_uuid"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	User       *User              `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Department *CompanyDepartment `gorm:"foreignKey:DepartmentUUID;references:UUID;constraint:OnDelete:CASCADE" json:"department,omitempty"`
}

func (UserDepartment) TableName() string { return "user_departments" }
