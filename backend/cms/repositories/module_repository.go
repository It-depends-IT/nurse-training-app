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

func (repo *ModuleRepository) scoped(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db, permissions, "department_uuid", departmentUUIDs)
}

func (repo *ModuleRepository) checkReferences(db *gorm.DB, permissions rbac.Permissions, module *models.Module) error {
	return checkInCompany(db, permissions, ref(departmentUUIDs, &module.DepartmentUUID))
}

func (repo *ModuleRepository) GetModules(permissions rbac.Permissions) ([]models.Module, error) {
	modules := make([]models.Module, 0)

	err := repo.scoped(repo.DB, permissions).Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(permissions rbac.Permissions, id uuid.UUID) (models.Module, error) {
	var module models.Module

	err := repo.scoped(repo.DB, permissions).First(&module, "uuid = ?", id).Error

	return module, err
}

func (repo *ModuleRepository) CreateModule(permissions rbac.Permissions, module *models.Module) error {
	return repo.CreateModuleWithTx(repo.DB, permissions, module)
}

func (repo *ModuleRepository) CreateModuleWithTx(tx *gorm.DB, permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(tx, permissions, module); err != nil {
		return err
	}

	return tx.Create(module).Error
}

func (repo *ModuleRepository) UpdateModule(permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(repo.DB, permissions, module); err != nil {
		return err
	}

	return updateAll(repo.scoped(repo.DB, permissions), module)
}

func (repo *ModuleRepository) DeleteModule(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB, permissions), &models.Module{}, "uuid = ?", id)
}
