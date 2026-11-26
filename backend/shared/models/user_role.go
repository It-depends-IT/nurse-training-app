package models

import "github.com/google/uuid"

type UserRole struct {
	UserUUID uuid.UUID `gorm:"type:uuid;primaryKey" json:"user_uuid"`
	RoleUUID uuid.UUID `gorm:"type:uuid;primaryKey;index" json:"role_uuid"`

	User *User `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Role *Role `gorm:"foreignKey:RoleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"role,omitempty"`
}

func (UserRole) TableName() string { return "user_roles" }
