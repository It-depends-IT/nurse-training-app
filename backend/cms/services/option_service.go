package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type OptionService struct {
	Repo *repositories.OptionRepository
}

func NewOptionService(repo *repositories.OptionRepository) *OptionService {
	return &OptionService{
		Repo: repo,
	}
}

func (s *OptionService) GetOptions() (any, error) {
	return s.Repo.GetOptions()
}

func (s *OptionService) GetOption(id string) (any, error) {
	return s.Repo.GetOption(id)
}

func (s *OptionService) CreateOption(option *models.Option) error {
	return s.Repo.CreateOption(option)
}

func (s *OptionService) UpdateOption(option *models.Option) error {
	return s.Repo.UpdateOption(option)
}

func (s *OptionService) DeleteOption(id string) error {
	return s.Repo.DeleteOption(id)
}
