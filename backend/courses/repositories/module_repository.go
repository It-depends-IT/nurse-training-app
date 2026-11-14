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

func (repo *ModuleRepository) GetModules(userId uuid.UUID) ([]models.Module, error) {
	modules := []models.Module{}

	err := repo.DB.Where("uuid IN (?)", userModuleIDs(repo.DB, userId)).Order("title").Find(&modules).Error

	return modules, err
}

func (repo *ModuleRepository) GetModule(userId uuid.UUID, id uuid.UUID) (models.Module, error) {
	var module models.Module

	err := repo.DB.Where("uuid = ?", id).Where("uuid IN (?)", userModuleIDs(repo.DB, userId)).First(&module).Error

	return module, err
}
