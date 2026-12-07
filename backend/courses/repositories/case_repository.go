package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GetCasesParams struct {
	ModuleID  uuid.UUID
	Type      *enums.CaseType
	SortBy    string
	SortOrder string
}

type CaseRepository struct {
	DB *gorm.DB
}

func NewCaseRepository(db *gorm.DB) *CaseRepository {
	return &CaseRepository{
		DB: db,
	}
}

func (repo *CaseRepository) GetCases(userId uuid.UUID, params GetCasesParams) ([]models.Case, error) {
	cases := []models.Case{}

	query := repo.DB.Where("module_uuid = ?", params.ModuleID).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId))

	if params.Type != nil {
		query = query.Where("type = ?", *params.Type)
	}

	// Default sorting
	sortColumn := "sort_index"
	sortOrder := "asc"

	if params.SortBy != "" {
		switch params.SortBy {
		case "name":
			sortColumn = "name"
		case "estimated_study_time":
			sortColumn = "estimated_study_time"
		case "sort_index":
			sortColumn = "sort_index"
		}
	}

	if params.SortOrder != "" {
		if params.SortOrder == "desc" {
			sortOrder = "desc"
		} else {
			sortOrder = "asc"
		}
	}

	err := query.Order(sortColumn + " " + sortOrder).
		Find(&cases).Error

	return cases, err
}

func (repo *CaseRepository) GetCase(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	var foundCase models.Case

	err := repo.DB.Where("module_uuid = ?", moduleId).
		Where("module_uuid IN (?)", userModuleIDs(repo.DB, userId)).
		Where("uuid = ?", id).
		First(&foundCase).Error

	return foundCase, err
}
