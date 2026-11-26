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

// grant is one permission of one of the user's roles. Resource and Access are
// nil for a role without permissions, such as the built-in roles.
type grant struct {
	Type        enums.RoleType
	CompanyUUID *uuid.UUID
	Resource    *enums.PermissionResource
	Access      *enums.PermissionAccess
}

// UserRoles selects the roles assigned to the user.
func UserRoles(db *gorm.DB, userId uuid.UUID) *gorm.DB {
	return db.Model(&models.Role{}).
		Joins("JOIN user_roles ON user_roles.role_uuid = roles.uuid").
		Where("user_roles.user_uuid = ?", userId)
}

// Load resolves the effective permissions of the user from all of their roles
// in a single query.
func Load(db *gorm.DB, user models.User) (Permissions, error) {
	permissions := Permissions{
		CompanyUUID: user.CompanyUUID,
		Resources:   map[enums.PermissionResource]enums.PermissionAccess{},
	}

	var grants []grant

	err := UserRoles(db, user.UUID).
		Select("roles.type, roles.company_uuid, role_permissions.resource, role_permissions.access").
		Joins("LEFT JOIN role_permissions ON role_permissions.role_uuid = roles.uuid").
		Scan(&grants).Error
	if err != nil {
		return Permissions{}, err
	}

	for _, grant := range grants {
		switch grant.Type {
		case enums.RoleTypeGeneralAdmin:
			permissions.GeneralAdmin = true
		case enums.RoleTypeCompanyAdmin:
			permissions.CompanyAdmin = true
		case enums.RoleTypeCustom:
			// A custom role of another company never grants anything here.
			if grant.CompanyUUID == nil || *grant.CompanyUUID != user.CompanyUUID {
				continue
			}
			if grant.Resource == nil || grant.Access == nil {
				continue
			}
			if !permissions.Resources[*grant.Resource].Includes(*grant.Access) {
				permissions.Resources[*grant.Resource] = *grant.Access
			}
		}
	}

	return permissions, nil
}

// AssignDefaultRoles gives a new user the roles their company marked as
// default.
func AssignDefaultRoles(db *gorm.DB, user models.User) error {
	roleIds := []uuid.UUID{}

	err := db.Model(&models.Role{}).
		Where("company_uuid = ?", user.CompanyUUID).
		Where("is_default = ?", true).
		Pluck("uuid", &roleIds).Error
	if err != nil || len(roleIds) == 0 {
		return err
	}

	userRoles := make([]models.UserRole, len(roleIds))
	for i, roleId := range roleIds {
		userRoles[i] = models.UserRole{UserUUID: user.UUID, RoleUUID: roleId}
	}

	return db.Create(&userRoles).Error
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
