package services

import (
	"backend/cms/repositories"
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

func (s *TheoryService) GetTheories() ([]models.Theory, error) {
	return s.Repo.GetTheories()
}

func (s *TheoryService) GetTheory(id uuid.UUID) (models.Theory, error) {
	return s.Repo.GetTheory(id)
}

func (s *TheoryService) CreateTheory(theory *models.Theory) error {
	return s.Repo.CreateTheory(theory)
}

func (s *TheoryService) UpdateTheory(theory *models.Theory) error {
	return s.Repo.UpdateTheory(theory)
}

func (s *TheoryService) DeleteTheory(id uuid.UUID) error {
	return s.Repo.DeleteTheory(id)
}
