package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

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

func (repo *CaseRepository) GetCases(userId uuid.UUID, moduleId uuid.UUID) ([]models.Case, error) {
	cases := []models.Case{}

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("status = ?", enums.ContentStatusPublished).
		Order("sort_index").
		Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	var foundCase models.Case

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("status = ?", enums.ContentStatusPublished).
		Where("uuid = ?", id).
		First(&foundCase).Error

	return foundCase, err
}
