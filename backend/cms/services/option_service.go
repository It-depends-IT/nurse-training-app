package services

import (
	"backend/cms/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type OptionService struct {
	Repo *repositories.OptionRepository
}

func NewOptionService(repo *repositories.OptionRepository) *OptionService {
	return &OptionService{
		Repo: repo,
	}
}

func (s *OptionService) GetOptions() ([]models.Option, error) {
	return s.Repo.GetOptions()
}

func (s *OptionService) GetOption(id uuid.UUID) (models.Option, error) {
	return s.Repo.GetOption(id)
}

func (s *OptionService) CreateOption(option *models.Option) error {
	return s.Repo.CreateOption(option)
}

func (s *OptionService) UpdateOption(option *models.Option) error {
	return s.Repo.UpdateOption(option)
}

func (s *OptionService) DeleteOption(id uuid.UUID) error {
	return s.Repo.DeleteOption(id)
}
