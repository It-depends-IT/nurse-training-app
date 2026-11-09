package repositories

import (
	"backend/shared/models"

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
	var modules []models.Module

	err := repo.DB.Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(id string) (models.Module, error) {
	var module models.Module

	err := repo.DB.First(&module, id).Error

	return module, err
}

func (repo *ModuleRepository) CreateModule(module *models.Module) error {
	return repo.DB.Create(module).Error
}

func (repo *ModuleRepository) UpdateModule(module *models.Module) error {
	return repo.DB.Save(module).Error
}

func (repo *ModuleRepository) DeleteModule(id string) error {
	return repo.DB.Delete(&models.Module{}, id).Error
}
