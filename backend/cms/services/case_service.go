package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type CaseService struct {
	Repo *repositories.CaseRepository
}

func NewCaseService(repo *repositories.CaseRepository) *CaseService {
	return &CaseService{
		Repo: repo,
	}
}

func (s *CaseService) GetCases() (any, error) {
	return s.Repo.GetCases()
}

func (s *CaseService) GetCase(id string) (any, error) {
	return s.Repo.GetCase(id)
}

func (s *CaseService) CreateCase(caseModel *models.Case) error {
	return s.Repo.CreateCase(caseModel)
}

func (s *CaseService) UpdateCase(caseModel *models.Case) error {
	return s.Repo.UpdateCase(caseModel)
}

func (s *CaseService) DeleteCase(id string) error {
	return s.Repo.DeleteCase(id)
}
