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
	var caseModel models.Case

	err := repo.DB.First(&caseModel, id).Error

	return caseModel, err
}

func (repo *CaseRepository) CreateCase(caseModel *models.Case) error {
	return repo.DB.Create(caseModel).Error
}

func (repo *CaseRepository) UpdateCase(caseModel *models.Case) error {
	return repo.DB.Save(caseModel).Error
}

func (repo *CaseRepository) DeleteCase(id string) error {
	return repo.DB.Delete(&models.Case{}, id).Error
}
