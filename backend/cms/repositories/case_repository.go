package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GetCasesParams struct {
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

func (repo *CaseRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "module_uuid", moduleUUIDs)
}

func (repo *CaseRepository) checkReferences(permissions rbac.Permissions, caseModel *models.Case) error {
	return checkInCompany(repo.DB, permissions,
		ref(moduleUUIDs, &caseModel.ModuleUUID),
		ref(questionUUIDs, caseModel.StartQuestionUUID),
	)
}

func (repo *CaseRepository) GetCases(permissions rbac.Permissions, params *GetCasesParams) ([]models.Case, error) {
	cases := []models.Case{}

	query := repo.scoped(permissions)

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

func (repo *CaseRepository) GetCase(permissions rbac.Permissions, id uuid.UUID) (models.Case, error) {
	var caseModel models.Case

	err := repo.scoped(permissions).First(&caseModel, "uuid = ?", id).Error

	return caseModel, err
}

func (repo *CaseRepository) CreateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(permissions, caseModel); err != nil {
		return err
	}

	return repo.DB.Create(caseModel).Error
}

func (repo *CaseRepository) UpdateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(permissions, caseModel); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), caseModel)
}

func (repo *CaseRepository) DeleteCase(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Case{}, "uuid = ?", id)
}
