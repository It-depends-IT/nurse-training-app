package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *OptionService) GetOptions(permissions rbac.Permissions) ([]models.Option, error) {
	return s.Repo.GetOptions(permissions)
}

func (s *OptionService) GetOptionsByQuestion(permissions rbac.Permissions, questionID uuid.UUID) ([]models.Option, error) {
	return s.Repo.GetOptionsByQuestion(permissions, questionID)
}

func (s *OptionService) GetOption(permissions rbac.Permissions, id uuid.UUID) (models.Option, error) {
	return s.Repo.GetOption(permissions, id)
}

func (s *OptionService) CreateOption(permissions rbac.Permissions, option *models.Option) error {
	return s.Repo.CreateOption(permissions, option)
}

func (s *OptionService) BulkCreate(options []*models.Option) error {
	return s.Repo.BulkCreate(options)
}

func (s *OptionService) UpdateOption(permissions rbac.Permissions, option *models.Option) (models.Option, error) {
	if err := s.Repo.UpdateOption(permissions, option); err != nil {
		return models.Option{}, err
	}

	return s.Repo.GetOption(permissions, option.UUID)
}

func (s *OptionService) DeleteOption(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteOption(permissions, id)
}
