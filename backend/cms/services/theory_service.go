package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

func (s *TheoryService) GetTheories(permissions rbac.Permissions, params *dto.GetTheoriesParams) ([]models.Theory, error) {
	return s.Repo.GetTheories(permissions, params)
}

func (s *TheoryService) GetTheory(permissions rbac.Permissions, id uuid.UUID) (models.Theory, error) {
	return s.Repo.GetTheory(permissions, id)
}

func (s *TheoryService) CreateTheory(ctx context.Context, permissions rbac.Permissions, theory *models.Theory) (models.Theory, error) {
	if err := s.Repo.CreateTheory(ctx, permissions, theory); err != nil {
		return models.Theory{}, err
	}

	return s.Repo.GetTheory(permissions, theory.UUID)
}

func (s *TheoryService) UpdateTheory(ctx context.Context, permissions rbac.Permissions, theory *models.Theory) (models.Theory, error) {
	if err := s.Repo.UpdateTheory(ctx, permissions, theory); err != nil {
		return models.Theory{}, err
	}

	return s.Repo.GetTheory(permissions, theory.UUID)
}

func (s *TheoryService) DeleteTheory(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteTheory(ctx, permissions, id)
}
