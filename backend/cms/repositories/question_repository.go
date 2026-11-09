package repositories

import (
	"backend/shared/models"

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
	var questions []models.Question

	err := repo.DB.Find(&questions).Error

	return questions, err
}

func (repo *QuestionRepository) GetQuestion(id string) (models.Question, error) {
	var question models.Question

	err := repo.DB.First(&question, id).Error

	return question, err
}

func (repo *QuestionRepository) CreateQuestion(question *models.Question) error {
	return repo.DB.Create(question).Error
}

func (repo *QuestionRepository) UpdateQuestion(question *models.Question) error {
	return repo.DB.Save(question).Error
}

func (repo *QuestionRepository) DeleteQuestion(id string) error {
	return repo.DB.Delete(&models.Question{}, id).Error
}
