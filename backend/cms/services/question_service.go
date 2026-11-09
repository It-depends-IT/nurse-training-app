package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type QuestionService struct {
	Repo *repositories.QuestionRepository
}

func NewQuestionService(repo *repositories.QuestionRepository) *QuestionService {
	return &QuestionService{
		Repo: repo,
	}
}

func (s *QuestionService) GetQuestions() (any, error) {
	return s.Repo.GetQuestions()
}

func (s *QuestionService) GetQuestion(id string) (any, error) {
	return s.Repo.GetQuestion(id)
}

func (s *QuestionService) CreateQuestion(question *models.Question) error {
	return s.Repo.CreateQuestion(question)
}

func (s *QuestionService) UpdateQuestion(question *models.Question) error {
	return s.Repo.UpdateQuestion(question)
}

func (s *QuestionService) DeleteQuestion(id string) error {
	return s.Repo.DeleteQuestion(id)
}
