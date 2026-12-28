package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"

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

func (repo *ModuleRepository) embedded(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(db, permissions), permissions, related("Department", departmentUUIDs, enums.PermissionResourceDepartments))
}

func (repo *ModuleRepository) GetModules(permissions rbac.Permissions, params *dto.GetModulesParams) ([]models.Module, error) {
	modules := make([]models.Module, 0)

	query := repo.embedded(filterStatus(repo.DB, params.Status), permissions)
	query = filterUUID(query, "department_uuid", params.DepartmentUUID)

	err := query.Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(permissions rbac.Permissions, id uuid.UUID) (models.Module, error) {
	var module models.Module

	err := repo.embedded(repo.DB, permissions).First(&module, "uuid = ?", id).Error

	return module, err
}

func (repo *ModuleRepository) CreateModule(ctx context.Context, permissions rbac.Permissions, module *models.Module) error {
	return repo.CreateModuleWithTx(repo.DB.WithContext(ctx), permissions, module)
}

func (repo *ModuleRepository) CreateModuleWithTx(tx *gorm.DB, permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(tx, permissions, module); err != nil {
		return err
	}

	return tx.Create(module).Error
}

func (repo *ModuleRepository) UpdateModule(ctx context.Context, permissions rbac.Permissions, module *models.Module) error {
	if err := repo.checkReferences(repo.DB, permissions, module); err != nil {
		return err
	}

	return updateContent(repo.scoped(repo.DB.WithContext(ctx), permissions), module, module.Status)
}

func (repo *ModuleRepository) DeleteModule(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB.WithContext(ctx), permissions), &models.Module{}, "uuid = ?", id)
}
