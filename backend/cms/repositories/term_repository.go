package repositories

import (
	"backend/shared/models"

	"gorm.io/gorm"
)

type TermRepository struct {
	DB *gorm.DB
}

func NewTermRepository(db *gorm.DB) *TermRepository {
	return &TermRepository{
		DB: db,
	}
}

func (repo *TermRepository) GetTerms() ([]models.Term, error) {
	var terms []models.Term

	err := repo.DB.Find(&terms).Error

	return terms, err
}

func (repo *TermRepository) GetTerm(id string) (models.Term, error) {
	var term models.Term

	err := repo.DB.First(&term, id).Error

	return term, err
}

func (repo *TermRepository) CreateTerm(term *models.Term) error {
	return repo.DB.Create(term).Error
}

func (repo *TermRepository) UpdateTerm(term *models.Term) error {
	return repo.DB.Save(term).Error
}

func (repo *TermRepository) DeleteTerm(id string) error {
	return repo.DB.Delete(&models.Term{}, id).Error
}
