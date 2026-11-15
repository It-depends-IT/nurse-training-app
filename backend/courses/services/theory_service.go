package services

import (
	"backend/courses/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type TheoryService struct {
	Repo *repositories.TheoryRepository
}

func NewTheoryService(repo *repositories.TheoryRepository) *TheoryService {
	return &TheoryService{
		Repo: repo,
	}
}

func (s *TheoryService) GetTheories(userId uuid.UUID, moduleId uuid.UUID) ([]models.Theory, error) {
	return s.Repo.GetTheories(userId, moduleId)
}

func (s *TheoryService) GetTheory(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.Theory, error) {
	return s.Repo.GetTheory(userId, moduleId, id)
}
