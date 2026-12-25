package services

import (
	"backend/auth/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrRoleNotFound = errors.New("role not found")
	ErrUnknownRole  = errors.New("the role does not exist in this company")
)

type UserRoleService struct {
	UserRoles *repositories.UserRoleRepository
	Users     *repositories.UserRepository
	Roles     *repositories.RoleRepository
}

func NewUserRoleService(userRoles *repositories.UserRoleRepository, users *repositories.UserRepository, roles *repositories.RoleRepository) *UserRoleService {
	return &UserRoleService{
		UserRoles: userRoles,
		Users:     users,
		Roles:     roles,
	}
}

func (s *UserRoleService) GetUserRoles(permissions rbac.Permissions, companyId uuid.UUID, userId uuid.UUID) ([]models.Role, error) {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessRead) {
		return nil, ErrForbidden
	}
	if err := s.checkCompanyUser(companyId, userId); err != nil {
		return nil, err
	}

	return s.UserRoles.GetUserRoles(userId)
}

func (s *UserRoleService) CreateUserRole(ctx context.Context, permissions rbac.Permissions, companyId uuid.UUID, userRole *models.UserRole) error {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessWrite) {
		return ErrForbidden
	}
	if err := s.checkCompanyUser(companyId, userRole.UserUUID); err != nil {
		return err
	}

	role, err := s.Roles.GetRole(companyId, userRole.RoleUUID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUnknownRole
	}
	if err != nil {
		return err
	}
	if !canGrant(permissions, companyId, role) {
		return ErrPermissionEscalation
	}

	return s.UserRoles.CreateUserRole(ctx, userRole)
}

func (s *UserRoleService) DeleteUserRole(ctx context.Context, permissions rbac.Permissions, companyId uuid.UUID, userId uuid.UUID, roleId uuid.UUID) error {
	if !permissions.Can(companyId, enums.PermissionResourceRoles, enums.PermissionAccessWrite) {
		return ErrForbidden
	}
	if err := s.checkCompanyUser(companyId, userId); err != nil {
		return err
	}

	role, err := s.Roles.GetRole(companyId, roleId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrRoleNotFound
	}
	if err != nil {
		return err
	}

	if !canGrant(permissions, companyId, role) {
		return ErrPermissionEscalation
	}

	return s.UserRoles.DeleteUserRole(ctx, userId, roleId)
}

func (s *UserRoleService) checkCompanyUser(companyId uuid.UUID, userId uuid.UUID) error {
	user, err := s.Users.GetUser(userId)
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.CompanyUUID != companyId) {
		return ErrUserNotFound
	}

	return err
}
