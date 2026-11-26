package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ModuleRepository struct {
	DB *gorm.DB
}

func NewModuleRepository(db *gorm.DB) *ModuleRepository {
	return &ModuleRepository{
		DB: db,
	}
}

func (repo *ModuleRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "department_uuid", departmentUUIDs)
}

// checkReferences makes sure the module only references rows of the user's company.
func (repo *ModuleRepository) checkReferences(permissions rbac.Permissions, module *models.Module) error {
	return checkInCompany(repo.DB, permissions, ref(departmentUUIDs, &module.DepartmentUUID))
}

func (repo *ModuleRepository) GetModules(permissions rbac.Permissions) ([]models.Module, error) {
	modules := []models.Module{}

	err := repo.scoped(permissions).Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(permissions rbac.Permissions, id uuid.UUID) (models.Module, error) {
	var module models.Module

	err := repo.scoped(permissions).First(&module, "uuid = ?", id).Error

	return module, err
}

func (repo *ModuleRepository) CreateModule(permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(permissions, module); err != nil {
		return err
	}

	return repo.DB.Create(module).Error
}

func (repo *ModuleRepository) UpdateModule(permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(permissions, module); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), module)
}

func (repo *ModuleRepository) DeleteModule(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Module{}, "uuid = ?", id)
}
