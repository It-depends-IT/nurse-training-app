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

func (repo *OptionRepository) checkReferences(permissions rbac.Permissions, option *models.Option) error {
	return checkInCompany(repo.DB, permissions,
		ref(questionUUIDs, &option.QuestionUUID),
		ref(questionUUIDs, option.NextQuestionUUID),
	)
}

func (repo *OptionRepository) GetOptions(permissions rbac.Permissions) ([]models.Option, error) {
	options := make([]models.Option, 0)

	err := repo.scoped(permissions).Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOptionsByQuestion(permissions rbac.Permissions, questionID uuid.UUID) ([]models.Option, error) {
	options := make([]models.Option, 0)

	err := repo.scoped(permissions).Where("question_uuid = ?", questionID).Find(&options).Error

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

func (repo *OptionRepository) BulkCreate(options []*models.Option) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		for _, option := range options {
			if err := tx.Create(option).Error; err != nil {
				return err
			}
		}
		return nil
	})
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
