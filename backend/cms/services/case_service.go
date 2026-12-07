package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *CaseService) GetCases(permissions rbac.Permissions, params *dto.GetCasesParams) ([]models.Case, error) {
	return s.Repo.GetCases(permissions, params)
}

func (s *CaseService) GetCase(permissions rbac.Permissions, id uuid.UUID) (models.Case, error) {
	return s.Repo.GetCase(permissions, id)
}

func (s *CaseService) CreateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	return s.Repo.CreateCase(permissions, caseModel)
}

func (s *CaseService) UpdateCase(permissions rbac.Permissions, caseModel *models.Case) error {
	return s.Repo.UpdateCase(permissions, caseModel)
}

func (s *CaseService) DeleteCase(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCase(permissions, id)
}
