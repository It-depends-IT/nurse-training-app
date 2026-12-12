package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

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

func (repo *TheoryRepository) GetTheories(userId uuid.UUID, moduleId uuid.UUID) ([]models.Theory, error) {
	theories := []models.Theory{}

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("status = ?", enums.ContentStatusPublished).
		Order("sort_index").
		Find(&theories).Error

	return theories, err
}

func (repo *TheoryRepository) GetTheory(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.Theory, error) {
	var theory models.Theory

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("status = ?", enums.ContentStatusPublished).
		Where("uuid = ?", id).
		First(&theory).Error

	return theory, err
}
