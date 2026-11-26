package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
)

type QuestionService struct {
	Repo *repositories.QuestionRepository
}

func NewQuestionService(repo *repositories.QuestionRepository) *QuestionService {
	return &QuestionService{
		Repo: repo,
	}
}

func (s *QuestionService) GetQuestions(permissions rbac.Permissions) ([]models.Question, error) {
	return s.Repo.GetQuestions(permissions)
}

func (s *QuestionService) GetQuestion(permissions rbac.Permissions, id uuid.UUID) (models.Question, error) {
	return s.Repo.GetQuestion(permissions, id)
}

func (s *QuestionService) CreateQuestion(permissions rbac.Permissions, question *models.Question) error {
	return s.Repo.CreateQuestion(permissions, question)
}

func (s *QuestionService) UpdateQuestion(permissions rbac.Permissions, question *models.Question) error {
	return s.Repo.UpdateQuestion(permissions, question)
}

func (s *QuestionService) DeleteQuestion(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteQuestion(permissions, id)
}
