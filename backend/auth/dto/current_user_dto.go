package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
)

type CurrentUserDto struct {
	models.User

	GeneralAdmin bool                `json:"general_admin,omitempty" doc:"Full access to every company. Left out when false."`
	CompanyAdmin bool                `json:"company_admin,omitempty" doc:"Full access to the user's own company. Left out when false."`
	Permissions  []RolePermissionDto `json:"permissions" doc:"Effective access per resource in the user's own company. Resources without access are left out."`

	Branding *models.CompanyBranding `json:"branding" doc:"Branding of the user's company, with its logo asset. Null when the company has no branding. The logo file is served by GET /api/courses/branding/logo."`
}

func NewCurrentUserDto(user models.User, permissions rbac.Permissions, branding *models.CompanyBranding) CurrentUserDto {
	resources := []RolePermissionDto{}
	for _, value := range enums.PermissionResourceEnum.Values {
		resource := enums.PermissionResource(value)

		switch {
		case permissions.Can(user.CompanyUUID, resource, enums.PermissionAccessWrite):
			resources = append(resources, RolePermissionDto{Resource: resource, Access: enums.PermissionAccessWrite})
		case permissions.Can(user.CompanyUUID, resource, enums.PermissionAccessRead):
			resources = append(resources, RolePermissionDto{Resource: resource, Access: enums.PermissionAccessRead})
		}
	}

	return CurrentUserDto{
		User:         user,
		GeneralAdmin: permissions.GeneralAdmin,
		CompanyAdmin: permissions.CompanyAdmin,
		Permissions:  resources,
		Branding:     branding,
	}
}
