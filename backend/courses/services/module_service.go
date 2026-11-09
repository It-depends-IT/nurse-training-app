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

func (s *ModuleService) GetModules() ([]models.Module, error) {
	return s.Repo.GetModules()
}

func (s *ModuleService) GetModule(id uuid.UUID) (models.Module, error) {
	return s.Repo.GetModule(id)
}
