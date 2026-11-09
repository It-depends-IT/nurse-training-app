package repositories

import (
	"backend/shared/models"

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

func (repo *CaseRepository) GetCases() ([]models.Case, error) {
	var cases []models.Case

	err := repo.DB.Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(id string) (models.Case, error) {
	var case_model models.Case

	err := repo.DB.First(&case_model, id).Error

	return case_model, err
}

func (repo *CaseRepository) CreateCase(case_model *models.Case) error {
	return repo.DB.Create(case_model).Error
}

func (repo *CaseRepository) UpdateCase(case_model *models.Case) error {
	return repo.DB.Save(case_model).Error
}

func (repo *CaseRepository) DeleteCase(id string) error {
	return repo.DB.Delete(&models.Case{}, id).Error
}
