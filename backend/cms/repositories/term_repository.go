package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"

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

func (repo *TermRepository) checkReferences(permissions rbac.Permissions, term *models.Term) error {
	return checkInCompany(repo.DB, permissions, ref(caseUUIDs, &term.CaseUUID))
}

func (repo *TermRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions, related("Case", caseUUIDs, enums.PermissionResourceCases))
}

func (repo *TermRepository) GetTerms(permissions rbac.Permissions, params *dto.GetTermsParams) ([]models.Term, error) {
	terms := []models.Term{}

	query := repo.embedded(permissions)
	query = filterUUID(query, "case_uuid", params.CaseUUID)

	err := query.Find(&terms).Error

	return terms, err
}

func (repo *TermRepository) GetTerm(permissions rbac.Permissions, id uuid.UUID) (models.Term, error) {
	var term models.Term

	err := repo.embedded(permissions).First(&term, "uuid = ?", id).Error

	return term, err
}

func (repo *TermRepository) CreateTerm(ctx context.Context, permissions rbac.Permissions, term *models.Term) error {
	if err := repo.checkReferences(permissions, term); err != nil {
		return err
	}

	return repo.DB.WithContext(ctx).Create(term).Error
}

func (repo *TermRepository) UpdateTerm(ctx context.Context, permissions rbac.Permissions, term *models.Term) error {
	if err := repo.checkReferences(permissions, term); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions).WithContext(ctx), term)
}

func (repo *TermRepository) DeleteTerm(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.Term{}, "uuid = ?", id)
}
