package services

import (
	"backend/courses/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type CaseService struct {
	Repo *repositories.CaseRepository
}

func NewCaseService(repo *repositories.CaseRepository) *CaseService {
	return &CaseService{
		Repo: repo,
	}
}

func (s *CaseService) GetCases(moduleId uuid.UUID) ([]models.Case, error) {
	return s.Repo.GetCases(moduleId)
}

func (s *CaseService) GetCase(moduleId uuid.UUID, id uuid.UUID) (models.Case, error) {
	return s.Repo.GetCase(moduleId, id)
}
