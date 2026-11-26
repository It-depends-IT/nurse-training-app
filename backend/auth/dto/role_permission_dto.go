package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type RolePermissionDto struct {
	Resource enums.PermissionResource `json:"resource"`
	Access   enums.PermissionAccess   `json:"access"`
}

func (in RolePermissionDto) ToModel(roleId uuid.UUID) models.RolePermission {
	return models.RolePermission{
		RoleUUID: roleId,
		Resource: in.Resource,
		Access:   in.Access,
	}
}
