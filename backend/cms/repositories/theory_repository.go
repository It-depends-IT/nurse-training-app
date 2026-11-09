package repositories

import (
	"backend/shared/models"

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
	var theories []models.Theory

	err := repo.DB.Find(&theories).Error

	return theories, err
}

func (repo *TheoryRepository) GetTheory(id string) (models.Theory, error) {
	var theory models.Theory

	err := repo.DB.First(&theory, id).Error

	return theory, err
}

func (repo *TheoryRepository) CreateTheory(theory *models.Theory) error {
	return repo.DB.Create(theory).Error
}

func (repo *TheoryRepository) UpdateTheory(theory *models.Theory) error {
	return repo.DB.Save(theory).Error
}

func (repo *TheoryRepository) DeleteTheory(id string) error {
	return repo.DB.Delete(&models.Theory{}, id).Error
}
