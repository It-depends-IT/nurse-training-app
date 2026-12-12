package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"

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

func (repo *CaseRepository) scoped(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db, permissions, "module_uuid", moduleUUIDs)
}

func (repo *CaseRepository) checkReferences(db *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	return checkInCompany(db, permissions,
		ref(moduleUUIDs, &caseModel.ModuleUUID),
		ref(questionUUIDs, caseModel.StartQuestionUUID),
	)
}

func (repo *CaseRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(repo.DB, permissions), permissions,
		related("Module", moduleUUIDs, enums.PermissionResourceModules),
		related("StartQuestion", questionUUIDs, enums.PermissionResourceQuestions),
	)
}

func (repo *CaseRepository) GetCases(permissions rbac.Permissions, params *dto.GetCasesParams) ([]models.Case, error) {
	cases := make([]models.Case, 0)

	query := filterUUID(repo.embedded(permissions), "module_uuid", params.ModuleUUID)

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

	err := repo.embedded(permissions).First(&caseModel, "uuid = ?", id).Error

	return caseModel, err
}

func (repo *CaseRepository) StartQuestionInCase(caseModel *models.Case) (bool, error) {
	if caseModel.StartQuestionUUID == nil {
		return true, nil
	}

	return questionInCase(repo.DB, *caseModel.StartQuestionUUID, caseModel.UUID)
}

func (repo *CaseRepository) CreateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	return repo.CreateCaseWithTx(repo.DB, permissions, caseModel)
}

func (repo *CaseRepository) CreateCaseWithTx(tx *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(tx, permissions, caseModel); err != nil {
		return err
	}

	return tx.Create(caseModel).Error
}

func (repo *CaseRepository) UpdateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	return repo.UpdateCaseWithTx(repo.DB, permissions, caseModel)
}

func (repo *CaseRepository) UpdateCaseWithTx(tx *gorm.DB, permissions rbac.Permissions, caseModel *models.Case) error {
	if err := repo.checkReferences(tx, permissions, caseModel); err != nil {
		return err
	}

	return updateAll(repo.scoped(tx, permissions), caseModel)
}

func (repo *CaseRepository) DeleteCase(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB, permissions), &models.Case{}, "uuid = ?", id)
}
