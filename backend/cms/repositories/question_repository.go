package repositories

import (
	"backend/cms/dto"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type QuestionRepository struct {
	DB *gorm.DB
}

func NewQuestionRepository(db *gorm.DB) *QuestionRepository {
	return &QuestionRepository{
		DB: db,
	}
}

func (repo *QuestionRepository) scoped(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db, permissions, "case_uuid", caseUUIDs)
}

func (repo *QuestionRepository) checkReferences(db *gorm.DB, permissions rbac.Permissions, question *models.Question) error {
	return checkInCompany(db, permissions,
		ref(caseUUIDs, &question.CaseUUID),
		ref(assetUUIDs, question.ImageUUID),
	)
}

func (repo *QuestionRepository) checkOptionReferences(db *gorm.DB, permissions rbac.Permissions, options []models.Option) error {
	refs := make([]reference, 0, 2*len(options))
	for i := range options {
		refs = append(refs,
			ref(questionUUIDs, options[i].NextQuestionUUID),
			ref(assetUUIDs, options[i].ImageUUID),
		)
	}

	return checkInCompany(db, permissions, refs...)
}

func (repo *QuestionRepository) NextQuestionsInCase(db *gorm.DB, caseId uuid.UUID, options []models.Option) (bool, error) {
	for i := range options {
		if options[i].NextQuestionUUID == nil {
			continue
		}
		if ok, err := questionInCase(db, *options[i].NextQuestionUUID, caseId); err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

func (repo *QuestionRepository) embedded(permissions rbac.Permissions) *gorm.DB {
	return withRelations(repo.scoped(repo.DB, permissions), permissions,
		related("Case", caseUUIDs, enums.PermissionResourceCases),
		related("Image", assetUUIDs, enums.PermissionResourceAssets),
	)
}

func (repo *QuestionRepository) GetQuestions(permissions rbac.Permissions, params *dto.GetQuestionsParams) ([]models.Question, error) {
	questions := make([]models.Question, 0)

	query := repo.embedded(permissions)
	query = filterUUID(query, "case_uuid", params.CaseUUID)

	err := query.Find(&questions).Error

	return questions, err
}

func (repo *QuestionRepository) GetQuestion(permissions rbac.Permissions, id uuid.UUID) (models.Question, error) {
	var question models.Question

	err := repo.embedded(permissions).First(&question, "uuid = ?", id).Error

	return question, err
}

func (repo *QuestionRepository) CreateQuestion(ctx context.Context, permissions rbac.Permissions, question *models.Question) error {
	return repo.CreateQuestionWithTx(repo.DB.WithContext(ctx), permissions, question)
}

func (repo *QuestionRepository) CreateQuestionWithTx(tx *gorm.DB, permissions rbac.Permissions, question *models.Question) error {
	if err := repo.checkReferences(tx, permissions, question); err != nil {
		return err
	}

	return tx.Create(question).Error
}

func (repo *QuestionRepository) UpdateQuestion(ctx context.Context, permissions rbac.Permissions, question *models.Question) error {
	if err := repo.checkReferences(repo.DB, permissions, question); err != nil {
		return err
	}

	return updateAll(repo.scoped(repo.DB.WithContext(ctx), permissions), question)
}

func (repo *QuestionRepository) DeleteQuestion(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB.WithContext(ctx), permissions), &models.Question{}, "uuid = ?", id)
}

func (repo *QuestionRepository) UpdateQuestionComplete(ctx context.Context, permissions rbac.Permissions, question *models.Question, options []models.Option) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existingQuestion models.Question
		err := repo.scoped(tx, permissions).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&existingQuestion, "uuid = ?", question.UUID).Error
		if err != nil {
			return err
		}

		if err := repo.checkReferences(tx, permissions, question); err != nil {
			return err
		}
		if err := repo.checkOptionReferences(tx, permissions, options); err != nil {
			return err
		}

		if err := updateAll(repo.scoped(tx, permissions), question); err != nil {
			return err
		}

		storedIds := []uuid.UUID{}
		err = tx.Model(&models.Option{}).Where("question_uuid = ?", question.UUID).Pluck("uuid", &storedIds).Error
		if err != nil {
			return err
		}

		optionIds := make([]uuid.UUID, len(options))
		for i := range options {
			if !slices.Contains(storedIds, options[i].UUID) {
				options[i].UUID = uuid.New()
			}
			options[i].QuestionUUID = question.UUID
			options[i].CreatedAt, options[i].UpdatedAt = time.Time{}, time.Time{}
			optionIds[i] = options[i].UUID
		}

		if err := upsertAll(tx, options); err != nil {
			return err
		}
		return deleteOthers(tx.Where("question_uuid = ?", question.UUID), &models.Option{}, optionIds)
	})
}

func (repo *QuestionRepository) CreateQuestionCompleteWithTx(tx *gorm.DB, permissions rbac.Permissions, question *models.Question, options []models.Option) error {
	if err := repo.checkReferences(tx, permissions, question); err != nil {
		return err
	}

	if err := tx.Create(question).Error; err != nil {
		return err
	}

	for i := range options {
		options[i].QuestionUUID = question.UUID
		options[i].CreatedAt, options[i].UpdatedAt = time.Time{}, time.Time{}
	}

	if len(options) > 0 {
		if err := repo.checkOptionReferences(tx, permissions, options); err != nil {
			return err
		}
		if err := tx.Omit(clause.Associations).Create(&options).Error; err != nil {
			return err
		}
	}

	return nil
}

func (repo *QuestionRepository) CreateQuestionComplete(ctx context.Context, permissions rbac.Permissions, question *models.Question, options []models.Option) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return repo.CreateQuestionCompleteWithTx(tx, permissions, question, options)
	})
}
