package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OptionRepository struct {
	DB *gorm.DB
}

func NewOptionRepository(db *gorm.DB) *OptionRepository {
	return &OptionRepository{
		DB: db,
	}
}

func (repo *OptionRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "question_uuid", questionUUIDs)
}

// checkReferences makes sure the option only references rows of the user's company.
func (repo *OptionRepository) checkReferences(permissions rbac.Permissions, option *models.Option) error {
	if err := checkInCompany(repo.DB, permissions, questionUUIDs, &option.QuestionUUID); err != nil {
		return err
	}
	return checkInCompany(repo.DB, permissions, questionUUIDs, option.NextQuestionUUID)
}

func (repo *OptionRepository) GetOptions(permissions rbac.Permissions) ([]models.Option, error) {
	options := []models.Option{}

	err := repo.scoped(permissions).Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOption(permissions rbac.Permissions, id uuid.UUID) (models.Option, error) {
	var option models.Option

	err := repo.scoped(permissions).First(&option, "uuid = ?", id).Error

	return option, err
}

func (repo *OptionRepository) CreateOption(permissions rbac.Permissions, option *models.Option) error {
	if err := repo.checkReferences(permissions, option); err != nil {
		return err
	}

	return repo.DB.Create(option).Error
}

func (repo *OptionRepository) UpdateOption(permissions rbac.Permissions, option *models.Option) error {
	if err := repo.checkReferences(permissions, option); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions), option)
}

func (repo *OptionRepository) DeleteOption(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Option{}, "uuid = ?", id)
}
