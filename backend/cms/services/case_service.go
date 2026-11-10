package services

import (
	"backend/cms/repositories"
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

func (s *CaseService) GetCases() ([]models.Case, error) {
	return s.Repo.GetCases()
}

func (s *CaseService) GetCase(id uuid.UUID) (models.Case, error) {
	return s.Repo.GetCase(id)
}

func (s *CaseService) CreateCase(caseModel *models.Case) error {
	return s.Repo.CreateCase(caseModel)
}

func (s *CaseService) UpdateCase(caseModel *models.Case) error {
	return s.Repo.UpdateCase(caseModel)
}

func (s *CaseService) DeleteCase(id uuid.UUID) error {
	return s.Repo.DeleteCase(id)
}
