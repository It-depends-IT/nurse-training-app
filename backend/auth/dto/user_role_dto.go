package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type UserRoleDto struct {
	RoleUUID uuid.UUID `json:"role_uuid"`
}

func (in UserRoleDto) ToModel(userId uuid.UUID) models.UserRole {
	return models.UserRole{
		UserUUID: userId,
		RoleUUID: in.RoleUUID,
	}
}
