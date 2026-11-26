package rbac

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Permissions struct {
	CompanyUUID  uuid.UUID
	GeneralAdmin bool
	CompanyAdmin bool
	Resources    map[enums.PermissionResource]enums.PermissionAccess
}

func Load(db *gorm.DB, user models.User) (Permissions, error) {
	permissions := Permissions{
		CompanyUUID: user.CompanyUUID,
		Resources:   map[enums.PermissionResource]enums.PermissionAccess{},
	}

	var roles []models.Role

	err := db.Preload("Permissions").
		Joins("JOIN user_roles ON user_roles.role_uuid = roles.uuid").
		Where("user_roles.user_uuid = ?", user.UUID).
		Find(&roles).Error
	if err != nil {
		return Permissions{}, err
	}

	for _, role := range roles {
		switch role.Type {
		case enums.RoleTypeGeneralAdmin:
			permissions.GeneralAdmin = true
		case enums.RoleTypeCompanyAdmin:
			permissions.CompanyAdmin = true
		case enums.RoleTypeCustom:
			// A custom role of another company never grants anything here.
			if role.CompanyUUID == nil || *role.CompanyUUID != user.CompanyUUID {
				continue
			}
			for _, permission := range role.Permissions {
				if !permissions.Resources[permission.Resource].Includes(permission.Access) {
					permissions.Resources[permission.Resource] = permission.Access
				}
			}
		}
	}

	return permissions, nil
}

func (p Permissions) Can(resource enums.PermissionResource, access enums.PermissionAccess) bool {
	if p.GeneralAdmin || p.CompanyAdmin {
		return true
	}
	return p.Resources[resource].Includes(access)
}

func (p Permissions) CanIn(companyId uuid.UUID, resource enums.PermissionResource, access enums.PermissionAccess) bool {
	if p.GeneralAdmin {
		return true
	}
	return companyId == p.CompanyUUID && p.Can(resource, access)
}

func (p Permissions) IsCompanyAdminOf(companyId uuid.UUID) bool {
	return p.GeneralAdmin || (p.CompanyAdmin && companyId == p.CompanyUUID)
}
