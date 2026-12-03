package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"strings"

	"github.com/google/uuid"
)

type RoleDto struct {
	Name        string              `json:"name" minLength:"1" maxLength:"255" pattern:"\\S" patternDescription:"not blank"`
	Description *string             `json:"description,omitempty" nullable:"true"`
	IsDefault   bool                `json:"is_default" doc:"Assign the role to users that are created in the CMS for this company, and to self-registered users once they verify their email address."`
	Permissions []RolePermissionDto `json:"permissions" doc:"Access per resource. Write access includes read access."`
}

func (in RoleDto) ToModel(companyId uuid.UUID, id uuid.UUID) models.Role {
	permissions := make([]models.RolePermission, len(in.Permissions))
	for i, permission := range in.Permissions {
		permissions[i] = permission.ToModel(id)
	}

	return models.Role{
		UUID:        id,
		CompanyUUID: &companyId,
		Name:        strings.TrimSpace(in.Name),
		Description: in.Description,
		Type:        enums.RoleTypeCustom,
		IsDefault:   in.IsDefault,
		Permissions: permissions,
	}
}
