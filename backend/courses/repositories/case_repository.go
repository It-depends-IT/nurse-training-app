package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CaseRepository struct {
	DB *gorm.DB
}

func NewCaseRepository(db *gorm.DB) *CaseRepository {
	return &CaseRepository{
		DB: db,
	}
}

func (repo *CaseRepository) GetCases(moduleId uuid.UUID) ([]models.Case, error) {
	cases := []models.Case{}

	err := repo.DB.Where("module_uuid = ?", moduleId).Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	var foundCase models.Case

	err := repo.DB.Where("module_uuid = ?", moduleId).Where("uuid = ?", id).First(&foundCase).Error

	return foundCase, err
}
