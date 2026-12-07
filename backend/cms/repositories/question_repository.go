package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
	"gorm.io/gorm"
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
	return checkInCompany(db, permissions, ref(caseUUIDs, &question.CaseUUID))
}

func (repo *QuestionRepository) checkOptionReferences(db *gorm.DB, permissions rbac.Permissions, options []models.Option) error {
	var refs []reference
	for i := range options {
		if options[i].NextQuestionUUID != nil {
			refs = append(refs, reference{
				rows: questionUUIDs,
				id:   options[i].NextQuestionUUID,
			})
		}
	}
	if len(refs) > 0 {
		return checkInCompany(db, permissions, refs...)
	}
	return nil
}

func (repo *QuestionRepository) GetQuestions(permissions rbac.Permissions) ([]models.Question, error) {
	questions := make([]models.Question, 0)

	err := repo.scoped(repo.DB, permissions).Find(&questions).Error

	return questions, err
}

func (repo *QuestionRepository) GetQuestion(permissions rbac.Permissions, id uuid.UUID) (models.Question, error) {
	var question models.Question

	err := repo.scoped(repo.DB, permissions).First(&question, "uuid = ?", id).Error

	return question, err
}

func (repo *QuestionRepository) CreateQuestion(permissions rbac.Permissions, question *models.Question) error {
	return repo.CreateQuestionWithTx(repo.DB, permissions, question)
}

func (repo *QuestionRepository) CreateQuestionWithTx(tx *gorm.DB, permissions rbac.Permissions, question *models.Question) error {
	if err := repo.checkReferences(tx, permissions, question); err != nil {
		return err
	}

	return tx.Create(question).Error
}

func (repo *QuestionRepository) BulkCreate(permissions rbac.Permissions, questions []*models.Question) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		for _, question := range questions {
			if err := repo.checkReferences(tx, permissions, question); err != nil {
				return err
			}
			if err := tx.Create(question).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (repo *QuestionRepository) UpdateQuestion(permissions rbac.Permissions, question *models.Question) error {
	if err := repo.checkReferences(repo.DB, permissions, question); err != nil {
		return err
	}

	return updateAll(repo.scoped(repo.DB, permissions), question)
}

func (repo *QuestionRepository) DeleteQuestion(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(repo.DB, permissions), &models.Question{}, "uuid = ?", id)
}

func (repo *QuestionRepository) UpdateQuestionComplete(permissions rbac.Permissions, question *models.Question, options []models.Option) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		var existingQuestion models.Question
		if err := repo.scoped(tx, permissions).Where("uuid = ?", question.UUID).First(&existingQuestion).Error; err != nil {
			return err
		}

		if err := repo.checkReferences(tx, permissions, question); err != nil {
			return err
		}

		if err := updateAll(repo.scoped(tx, permissions), question); err != nil {
			return err
		}

		if err := tx.Where("question_uuid = ?", question.UUID).Delete(&models.Option{}).Error; err != nil {
			return err
		}

		if len(options) > 0 {
			for i := range options {
				options[i].QuestionUUID = question.UUID
			}
			if err := repo.checkOptionReferences(tx, permissions, options); err != nil {
				return err
			}
			if err := tx.Create(&options).Error; err != nil {
				return err
			}
		}

		return nil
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
	}

	if len(options) > 0 {
		if err := repo.checkOptionReferences(tx, permissions, options); err != nil {
			return err
		}
		if err := tx.Create(&options).Error; err != nil {
			return err
		}
	}

	return nil
}

func (repo *QuestionRepository) CreateQuestionComplete(permissions rbac.Permissions, question *models.Question, options []models.Option) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		return repo.CreateQuestionCompleteWithTx(tx, permissions, question, options)
	})
}
