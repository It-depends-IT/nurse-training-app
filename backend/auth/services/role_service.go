package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrForbidden            = errors.New("insufficient permissions")
	ErrPermissionEscalation = errors.New("you can only grant permissions you have yourself")
	ErrSystemRole           = errors.New("built-in roles cannot be changed")
	ErrDuplicatePermission  = errors.New("each resource can only be listed once per role")
)

type RoleService struct {
	Repo *repositories.RoleRepository
}

func NewRoleService(repo *repositories.RoleRepository) *RoleService {
	return &RoleService{
		Repo: repo,
	}
}

func (s *RoleService) GetRoles(permissions rbac.Permissions, companyId uuid.UUID) ([]models.Role, error) {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessRead) {
		return nil, ErrForbidden
	}

	return s.Repo.GetRoles(companyId)
}

func (s *RoleService) GetRole(permissions rbac.Permissions, companyId uuid.UUID, id uuid.UUID) (models.Role, error) {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessRead) {
		return models.Role{}, ErrForbidden
	}

	return s.Repo.GetRole(companyId, id)
}

func (s *RoleService) CreateRole(ctx context.Context, permissions rbac.Permissions, role *models.Role) error {
	companyId := *role.CompanyUUID

	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessWrite) {
		return ErrForbidden
	}
	if err := validatePermissions(role.Permissions); err != nil {
		return err
	}
	if !canGrant(permissions, companyId, *role) {
		return ErrPermissionEscalation
	}

	return s.Repo.CreateRole(ctx, role)
}

func (s *RoleService) UpdateRole(ctx context.Context, permissions rbac.Permissions, role *models.Role) error {
	companyId := *role.CompanyUUID

	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessWrite) {
		return ErrForbidden
	}
	if err := validatePermissions(role.Permissions); err != nil {
		return err
	}

	existing, err := s.Repo.GetRole(companyId, role.UUID)
	if err != nil {
		return err
	}
	if existing.Type != enums.RoleTypeCustom {
		return ErrSystemRole
	}

	if !canGrant(permissions, companyId, existing) || !canGrant(permissions, companyId, *role) {
		return ErrPermissionEscalation
	}

	return s.Repo.UpdateRole(ctx, role)
}

func (s *RoleService) DeleteRole(ctx context.Context, permissions rbac.Permissions, companyId uuid.UUID, id uuid.UUID) error {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessWrite) {
		return ErrForbidden
	}

	existing, err := s.Repo.GetRole(companyId, id)
	if err != nil {
		return err
	}
	if existing.Type != enums.RoleTypeCustom {
		return ErrSystemRole
	}
	if !canGrant(permissions, companyId, existing) {
		return ErrPermissionEscalation
	}

	return s.Repo.DeleteRole(ctx, companyId, id)
}

func validatePermissions(permissions []models.RolePermission) error {
	seen := map[enums.PermissionResource]bool{}
	for _, permission := range permissions {
		if seen[permission.Resource] {
			return ErrDuplicatePermission
		}
		seen[permission.Resource] = true
	}

	return nil
}

func canGrant(permissions rbac.Permissions, companyId uuid.UUID, role models.Role) bool {
	switch role.Type {
	case enums.RoleTypeGeneralAdmin:
		return permissions.GeneralAdmin
	case enums.RoleTypeCompanyAdmin:
		return permissions.IsCompanyAdminOf(companyId)
	default:
		for _, permission := range role.Permissions {
			if !permissions.Can(companyId, permission.Resource, permission.Access) {
				return false
			}
		}
		return true
	}
}
