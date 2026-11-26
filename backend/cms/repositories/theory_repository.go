package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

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

func (repo *TheoryRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "module_uuid", moduleUUIDs)
}

// checkReferences makes sure the theory only references rows of the user's company.
func (repo *TheoryRepository) checkReferences(permissions rbac.Permissions, theory *models.Theory) error {
	return checkInCompany(repo.DB, permissions, ref(moduleUUIDs, &theory.ModuleUUID))
}

func (repo *TheoryRepository) GetTheories(permissions rbac.Permissions) ([]models.Theory, error) {
	theories := []models.Theory{}

	err := repo.scoped(permissions).Find(&theories).Error

	return theories, err
}

func (repo *TheoryRepository) GetTheory(permissions rbac.Permissions, id uuid.UUID) (models.Theory, error) {
	var theory models.Theory

	err := repo.scoped(permissions).First(&theory, "uuid = ?", id).Error

	return theory, err
}

func (repo *TheoryRepository) CreateTheory(permissions rbac.Permissions, theory *models.Theory) error {
	if err := repo.checkReferences(permissions, theory); err != nil {
		return err
	}

	return repo.DB.Create(theory).Error
}

func (repo *TheoryRepository) UpdateTheory(permissions rbac.Permissions, theory *models.Theory) error {
	if err := repo.checkReferences(permissions, theory); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), theory)
}

func (repo *TheoryRepository) DeleteTheory(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Theory{}, "uuid = ?", id)
}
