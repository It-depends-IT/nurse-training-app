package services

import (
	"backend/cms/repositories"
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

func (s *ModuleService) CreateModule(module *models.Module) error {
	return s.Repo.CreateModule(module)
}

func (s *ModuleService) UpdateModule(module *models.Module) error {
	return s.Repo.UpdateModule(module)
}

func (s *ModuleService) DeleteModule(id uuid.UUID) error {
	return s.Repo.DeleteModule(id)
}
