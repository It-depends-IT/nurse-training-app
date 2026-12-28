package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

	err := rbac.UserRoles(repo.DB, userId).
		Preload("Permissions").
		Order("roles.type").
		Order("roles.name").
		Find(&roles).Error

	return roles, err
}

func (repo *UserRoleRepository) CreateUserRole(ctx context.Context, userRole *models.UserRole) error {
	return repo.DB.WithContext(ctx).Create(userRole).Error
}

func (repo *UserRoleRepository) DeleteUserRole(ctx context.Context, userId uuid.UUID, roleId uuid.UUID) error {
	res := repo.DB.WithContext(ctx).Where("user_uuid = ?", userId).Where("role_uuid = ?", roleId).Delete(&models.UserRole{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
