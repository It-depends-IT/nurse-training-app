package models

import "github.com/google/uuid"

type UserDepartment struct {
	UserUUID       uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_uuid"`
	DepartmentUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"department_uuid"`

	User       *User              `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Department *CompanyDepartment `gorm:"foreignKey:DepartmentUUID;references:UUID;constraint:OnDelete:CASCADE" json:"department,omitempty"`
}

func (UserDepartment) TableName() string { return "user_departments" }
