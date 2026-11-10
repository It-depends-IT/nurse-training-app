package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TheoryRepository struct {
	DB *gorm.DB
}

func NewTheoryRepository(db *gorm.DB) *TheoryRepository {
	return &TheoryRepository{
		DB: db,
	}
}

func (repo *TheoryRepository) GetTheories() ([]models.Theory, error) {
	theories := []models.Theory{}

	err := repo.DB.Find(&theories).Error

	return theories, err
}

func (repo *TheoryRepository) GetTheory(id uuid.UUID) (models.Theory, error) {
	var theory models.Theory

	err := repo.DB.First(&theory, "uuid = ?", id).Error

	return theory, err
}

func (repo *TheoryRepository) CreateTheory(theory *models.Theory) error {
	return repo.DB.Create(theory).Error
}

func (repo *TheoryRepository) UpdateTheory(theory *models.Theory) error {
	return updateAll(repo.DB, theory)
}

func (repo *TheoryRepository) DeleteTheory(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Theory{}, "uuid = ?", id)
}
