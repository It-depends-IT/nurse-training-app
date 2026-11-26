package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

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

func (repo *TermRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "case_uuid", caseUUIDs)
}

// checkReferences makes sure the term only references rows of the user's company.
func (repo *TermRepository) checkReferences(permissions rbac.Permissions, term *models.Term) error {
	return checkInCompany(repo.DB, permissions, ref(caseUUIDs, &term.CaseUUID))
}

func (repo *TermRepository) GetTerms(permissions rbac.Permissions) ([]models.Term, error) {
	terms := []models.Term{}

	err := repo.scoped(permissions).Find(&terms).Error

	return terms, err
}

func (repo *TermRepository) GetTerm(permissions rbac.Permissions, id uuid.UUID) (models.Term, error) {
	var term models.Term

	err := repo.scoped(permissions).First(&term, "uuid = ?", id).Error

	return term, err
}

func (repo *TermRepository) CreateTerm(permissions rbac.Permissions, term *models.Term) error {
	if err := repo.checkReferences(permissions, term); err != nil {
		return err
	}

	return repo.DB.Create(term).Error
}

func (repo *TermRepository) UpdateTerm(permissions rbac.Permissions, term *models.Term) error {
	if err := repo.checkReferences(permissions, term); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), term)
}

func (repo *TermRepository) DeleteTerm(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Term{}, "uuid = ?", id)
}
