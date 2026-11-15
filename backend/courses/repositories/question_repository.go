package repositories

import (
	"backend/shared/models"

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

func (repo *QuestionRepository) GetQuestion(caseId uuid.UUID, id uuid.UUID) (models.Question, error) {
	var question models.Question

	err := repo.DB.Where("case_uuid = ?", caseId).Where("uuid = ?", id).First(&question).Error

	return question, err
}

func (repo *QuestionRepository) GetOptions(questionId uuid.UUID) ([]models.Option, error) {
	options := []models.Option{}

	err := repo.DB.Preload("Image").Where("question_uuid = ?", questionId).Order("sort_index").Find(&options).Error

	return options, err
}

func (repo *QuestionRepository) GetOption(questionId uuid.UUID, id uuid.UUID) (models.Option, error) {
	var option models.Option

	err := repo.DB.Where("question_uuid = ?", questionId).Where("uuid = ?", id).First(&option).Error

	return option, err
}
