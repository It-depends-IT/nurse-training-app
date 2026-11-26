package repositories

import (
	"backend/shared/models"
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

func (repo *CaseRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "module_uuid", moduleUUIDs)
}

// checkReferences makes sure the case only references rows of the user's company.
func (repo *CaseRepository) checkReferences(permissions rbac.Permissions, caseModel *models.Case) error {
	if err := checkInCompany(repo.DB, permissions, moduleUUIDs, &caseModel.ModuleUUID); err != nil {
		return err
	}
	return checkInCompany(repo.DB, permissions, questionUUIDs, caseModel.StartQuestionUUID)
}

func (repo *CaseRepository) GetCases(permissions rbac.Permissions) ([]models.Case, error) {
	cases := []models.Case{}

	err := repo.scoped(permissions).Find(&cases).Error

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
