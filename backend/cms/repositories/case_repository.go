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

func (repo *CaseRepository) GetCases() ([]models.Case, error) {
	cases := []models.Case{}

	err := repo.DB.Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(id uuid.UUID) (models.Case, error) {
	var caseModel models.Case

	err := repo.DB.First(&caseModel, "uuid = ?", id).Error

	return caseModel, err
}

func (repo *CaseRepository) CreateCase(caseModel *models.Case) error {
	return repo.DB.Create(caseModel).Error
}

func (repo *CaseRepository) UpdateCase(caseModel *models.Case) error {
	return updateAll(repo.DB, caseModel)
}

func (repo *CaseRepository) DeleteCase(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Case{}, "uuid = ?", id)
}
