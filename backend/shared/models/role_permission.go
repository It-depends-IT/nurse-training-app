package models

import (
	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type RolePermission struct {
	RoleUUID uuid.UUID                `gorm:"type:uuid;primaryKey" json:"role_uuid"`
	Resource enums.PermissionResource `gorm:"type:permission_resource;primaryKey" json:"resource"`
	Access   enums.PermissionAccess   `gorm:"type:permission_access;not null" json:"access"`
}

func (RolePermission) TableName() string { return "role_permissions" }
