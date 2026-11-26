package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *TheoryService) GetTheories(permissions rbac.Permissions) ([]models.Theory, error) {
	return s.Repo.GetTheories(permissions)
}

func (s *TheoryService) GetTheory(permissions rbac.Permissions, id uuid.UUID) (models.Theory, error) {
	return s.Repo.GetTheory(permissions, id)
}

func (s *TheoryService) CreateTheory(permissions rbac.Permissions, theory *models.Theory) error {
	return s.Repo.CreateTheory(permissions, theory)
}

func (s *TheoryService) UpdateTheory(permissions rbac.Permissions, theory *models.Theory) error {
	return s.Repo.UpdateTheory(permissions, theory)
}

func (s *TheoryService) DeleteTheory(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteTheory(permissions, id)
}
