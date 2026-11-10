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

func (repo *QuestionRepository) GetQuestions() ([]models.Question, error) {
	questions := []models.Question{}

	err := repo.DB.Find(&questions).Error

	return questions, err
}

func (repo *QuestionRepository) GetQuestion(id uuid.UUID) (models.Question, error) {
	var question models.Question

	err := repo.DB.First(&question, "uuid = ?", id).Error

	return question, err
}

func (repo *QuestionRepository) CreateQuestion(question *models.Question) error {
	return repo.DB.Create(question).Error
}

func (repo *QuestionRepository) UpdateQuestion(question *models.Question) error {
	return updateAll(repo.DB, question)
}

func (repo *QuestionRepository) DeleteQuestion(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Question{}, "uuid = ?", id)
}
