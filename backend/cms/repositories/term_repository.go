package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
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
	terms := []models.Term{}

	err := repo.DB.Find(&terms).Error

	return terms, err
}

func (repo *TermRepository) GetTerm(id uuid.UUID) (models.Term, error) {
	var term models.Term

	err := repo.DB.First(&term, "uuid = ?", id).Error

	return term, err
}

func (repo *TermRepository) CreateTerm(term *models.Term) error {
	return repo.DB.Create(term).Error
}

func (repo *TermRepository) UpdateTerm(term *models.Term) error {
	return updateAll(repo.DB, term)
}

func (repo *TermRepository) DeleteTerm(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Term{}, "uuid = ?", id)
}
