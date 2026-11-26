package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoleRepository struct {
	DB *gorm.DB
}

func NewRoleRepository(db *gorm.DB) *RoleRepository {
	return &RoleRepository{
		DB: db,
	}
}

func (repo *RoleRepository) GetRoles(companyId uuid.UUID) ([]models.Role, error) {
	roles := []models.Role{}

	err := repo.DB.Preload("Permissions").
		Where("(company_uuid = ? OR company_uuid IS NULL)", companyId).
		Order("type").
		Order("name").
		Find(&roles).Error

	return roles, err
}

func (repo *RoleRepository) GetRole(companyId uuid.UUID, id uuid.UUID) (models.Role, error) {
	var role models.Role

	err := repo.DB.Preload("Permissions").
		Where("uuid = ?", id).
		Where("(company_uuid = ? OR company_uuid IS NULL)", companyId).
		First(&role).Error

	return role, err
}

func (repo *RoleRepository) GetDefaultRoles(companyId uuid.UUID) ([]models.Role, error) {
	roles := []models.Role{}

	err := repo.DB.Where("company_uuid = ?", companyId).Where("is_default = ?", true).Find(&roles).Error

	return roles, err
}

func (repo *RoleRepository) CreateRole(role *models.Role) error {
	return repo.DB.Create(role).Error
}

func (repo *RoleRepository) UpdateRole(role *models.Role) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Role{}).
			Where("uuid = ?", role.UUID).
			Where("company_uuid = ?", role.CompanyUUID).
			Where("type = ?", enums.RoleTypeCustom).
			Updates(map[string]any{
				"name":        role.Name,
				"description": role.Description,
				"is_default":  role.IsDefault,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Where("role_uuid = ?", role.UUID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}
		if len(role.Permissions) == 0 {
			return nil
		}

		return tx.Create(&role.Permissions).Error
	})
}

func (repo *RoleRepository) DeleteRole(companyId uuid.UUID, id uuid.UUID) error {
	res := repo.DB.Where("uuid = ?", id).
		Where("company_uuid = ?", companyId).
		Where("type = ?", enums.RoleTypeCustom).
		Delete(&models.Role{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
