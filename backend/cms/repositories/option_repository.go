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
		ref(assetUUIDs, option.ImageUUID),
	)
}

func (repo *OptionRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(permissions), permissions,
		related("Question", questionUUIDs, enums.PermissionResourceQuestions),
		related("NextQuestion", questionUUIDs, enums.PermissionResourceQuestions),
		related("Image", assetUUIDs, enums.PermissionResourceAssets),
	)
}

func (repo *OptionRepository) GetOptions(permissions rbac.Permissions, params *dto.GetOptionsParams) ([]models.Option, error) {
	options := make([]models.Option, 0)

	query := repo.embedded(permissions)
	query = filterUUID(query, "question_uuid", params.QuestionUUID)

	err := query.Order("sort_index").Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOptionsByQuestion(permissions rbac.Permissions, questionID uuid.UUID) ([]models.Option, error) {
	options := make([]models.Option, 0)

	err := repo.scoped(permissions).Where("question_uuid = ?", questionID).Order("sort_index").Find(&options).Error

	return options, err
}

func (repo *OptionRepository) GetOption(permissions rbac.Permissions, id uuid.UUID) (models.Option, error) {
	var option models.Option

	err := repo.embedded(permissions).First(&option, "uuid = ?", id).Error

	return option, err
}

func (repo *OptionRepository) NextQuestionInCase(option *models.Option) (bool, error) {
	if option.NextQuestionUUID == nil {
		return true, nil
	}

	var count int64
	err := repo.DB.Model(&models.Question{}).
		Where("uuid = ?", *option.NextQuestionUUID).
		Where("case_uuid IN (?)", newDB(repo.DB).Model(&models.Question{}).
			Select("case_uuid").
			Where("uuid = ?", option.QuestionUUID)).
		Count(&count).Error

	return count > 0, err
}

func (repo *OptionRepository) CreateOption(ctx context.Context, permissions rbac.Permissions, option *models.Option) error {
	if err := repo.checkReferences(permissions, option); err != nil {
		return err
	}

	return repo.DB.WithContext(ctx).Create(option).Error
}

func (repo *OptionRepository) UpdateOption(ctx context.Context, permissions rbac.Permissions, option *models.Option) error {
	if err := repo.checkReferences(permissions, option); err != nil {
		return err
	}

	return updateAll(repo.scoped(permissions).WithContext(ctx), option)
}

func (repo *OptionRepository) DeleteOption(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.Option{}, "uuid = ?", id)
}
