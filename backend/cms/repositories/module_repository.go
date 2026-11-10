package repositories

import (
	"backend/shared/models"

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

func (repo *ModuleRepository) GetModules() ([]models.Module, error) {
	modules := []models.Module{}

	err := repo.DB.Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(id uuid.UUID) (models.Module, error) {
	var module models.Module

	err := repo.DB.First(&module, "uuid = ?", id).Error

	return module, err
}

func (repo *ModuleRepository) CreateModule(module *models.Module) error {
	return repo.DB.Create(module).Error
}

func (repo *ModuleRepository) UpdateModule(module *models.Module) error {
	return updateAll(repo.DB, module)
}

func (repo *ModuleRepository) DeleteModule(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Module{}, "uuid = ?", id)
}
