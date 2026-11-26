package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
)

type TermService struct {
	Repo *repositories.TermRepository
}

func NewTermService(repo *repositories.TermRepository) *TermService {
	return &TermService{
		Repo: repo,
	}
}

func (s *TermService) GetTerms(permissions rbac.Permissions) ([]models.Term, error) {
	return s.Repo.GetTerms(permissions)
}

func (s *TermService) GetTerm(permissions rbac.Permissions, id uuid.UUID) (models.Term, error) {
	return s.Repo.GetTerm(permissions, id)
}

func (s *TermService) CreateTerm(permissions rbac.Permissions, term *models.Term) error {
	return s.Repo.CreateTerm(permissions, term)
}

func (s *TermService) UpdateTerm(permissions rbac.Permissions, term *models.Term) error {
	return s.Repo.UpdateTerm(permissions, term)
}

func (s *TermService) DeleteTerm(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteTerm(permissions, id)
}
