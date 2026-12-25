package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

func (s *TermService) GetTerms(permissions rbac.Permissions, params *dto.GetTermsParams) ([]models.Term, error) {
	return s.Repo.GetTerms(permissions, params)
}

func (s *TermService) GetTerm(permissions rbac.Permissions, id uuid.UUID) (models.Term, error) {
	return s.Repo.GetTerm(permissions, id)
}

func (s *TermService) CreateTerm(ctx context.Context, permissions rbac.Permissions, term *models.Term) (models.Term, error) {
	if err := s.Repo.CreateTerm(ctx, permissions, term); err != nil {
		return models.Term{}, err
	}

	return s.Repo.GetTerm(permissions, term.UUID)
}

func (s *TermService) UpdateTerm(ctx context.Context, permissions rbac.Permissions, term *models.Term) (models.Term, error) {
	if err := s.Repo.UpdateTerm(ctx, permissions, term); err != nil {
		return models.Term{}, err
	}

	return s.Repo.GetTerm(permissions, term.UUID)
}

func (s *TermService) DeleteTerm(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteTerm(ctx, permissions, id)
}
