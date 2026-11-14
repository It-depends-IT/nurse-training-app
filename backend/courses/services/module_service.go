package services

import (
	"backend/courses/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type ModuleService struct {
	Repo *repositories.ModuleRepository
}

func NewModuleService(repo *repositories.ModuleRepository) *ModuleService {
	return &ModuleService{
		Repo: repo,
	}
}

func (s *ModuleService) GetModules(userId uuid.UUID) ([]models.Module, error) {
	return s.Repo.GetModules(userId)
}

func (s *ModuleService) GetModule(userId uuid.UUID, id uuid.UUID) (models.Module, error) {
	return s.Repo.GetModule(userId, id)
}
