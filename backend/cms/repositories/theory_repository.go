package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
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

func (repo *TheoryRepository) scoped(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db, permissions, "module_uuid", moduleUUIDs)
}

func (repo *TheoryRepository) checkReferences(permissions rbac.Permissions, theory *models.Theory) error {
	return checkInCompany(repo.DB, permissions, ref(moduleUUIDs, &theory.ModuleUUID))
}

func (repo *TheoryRepository) embedded(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(db, permissions), permissions, related("Module", moduleUUIDs, enums.PermissionResourceModules))
}

func (repo *TheoryRepository) GetTheories(permissions rbac.Permissions, params *dto.GetTheoriesParams) ([]models.Theory, error) {
	theories := []models.Theory{}

	query := repo.embedded(filterStatus(repo.DB, params.Status), permissions)
	query = filterUUID(query, "module_uuid", params.ModuleUUID)

	err := query.Order("sort_index").Find(&theories).Error

	return theories, err
}

func (repo *TheoryRepository) GetTheory(permissions rbac.Permissions, id uuid.UUID) (models.Theory, error) {
	var theory models.Theory

	err := repo.embedded(repo.DB, permissions).First(&theory, "uuid = ?", id).Error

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

	return updateContent(repo.scoped(repo.DB, permissions), theory, theory.Status)
}

func (repo *TheoryRepository) DeleteTheory(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB, permissions), &models.Theory{}, "uuid = ?", id)
}
