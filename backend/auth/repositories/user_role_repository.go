package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserRoleRepository struct {
	DB *gorm.DB
}

func NewUserRoleRepository(db *gorm.DB) *UserRoleRepository {
	return &UserRoleRepository{
		DB: db,
	}
}

func (repo *UserRoleRepository) GetUserRoles(userId uuid.UUID) ([]models.Role, error) {
	roles := []models.Role{}

	err := repo.DB.Preload("Permissions").
		Joins("JOIN user_roles ON user_roles.role_uuid = roles.uuid").
		Where("user_roles.user_uuid = ?", userId).
		Order("roles.type").
		Order("roles.name").
		Find(&roles).Error

	return roles, err
}

// GetPermissions resolves the effective permissions of the user from all of
// their roles.
func (repo *UserRoleRepository) GetPermissions(user models.User) (rbac.Permissions, error) {
	return rbac.Load(repo.DB, user)
}

func (repo *UserRoleRepository) CreateUserRole(userRole *models.UserRole) error {
	return repo.DB.Create(userRole).Error
}

func (repo *UserRoleRepository) DeleteUserRole(userId uuid.UUID, roleId uuid.UUID) error {
	res := repo.DB.Where("user_uuid = ?", userId).Where("role_uuid = ?", roleId).Delete(&models.UserRole{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
