package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type TheoryService struct {
	Repo *repositories.TheoryRepository
}

func NewTheoryService(repo *repositories.TheoryRepository) *TheoryService {
	return &TheoryService{
		Repo: repo,
	}
}

func (s *TheoryService) GetTheories() (any, error) {
	return s.Repo.GetTheories()
}

func (s *TheoryService) GetTheory(id string) (any, error) {
	return s.Repo.GetTheory(id)
}

func (s *TheoryService) CreateTheory(theory *models.Theory) error {
	return s.Repo.CreateTheory(theory)
}

func (s *TheoryService) UpdateTheory(theory *models.Theory) error {
	return s.Repo.UpdateTheory(theory)
}

func (s *TheoryService) DeleteTheory(id string) error {
	return s.Repo.DeleteTheory(id)
}
