package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

func (s *OptionService) GetOptions(permissions rbac.Permissions, params *dto.GetOptionsParams) ([]models.Option, error) {
	return s.Repo.GetOptions(permissions, params)
}

func (s *OptionService) GetOptionsByQuestion(permissions rbac.Permissions, questionID uuid.UUID) ([]models.Option, error) {
	return s.Repo.GetOptionsByQuestion(permissions, questionID)
}

func (s *OptionService) GetOption(permissions rbac.Permissions, id uuid.UUID) (models.Option, error) {
	return s.Repo.GetOption(permissions, id)
}

func (s *OptionService) CreateOption(ctx context.Context, permissions rbac.Permissions, option *models.Option) (models.Option, error) {
	if err := s.checkQuestion(option); err != nil {
		return models.Option{}, err
	}
	if err := s.Repo.CreateOption(ctx, permissions, option); err != nil {
		return models.Option{}, err
	}

	return s.Repo.GetOption(permissions, option.UUID)
}

func (s *OptionService) UpdateOption(ctx context.Context, permissions rbac.Permissions, option *models.Option) (models.Option, error) {
	if err := s.checkQuestion(option); err != nil {
		return models.Option{}, err
	}
	if err := s.Repo.UpdateOption(ctx, permissions, option); err != nil {
		return models.Option{}, err
	}

	return s.Repo.GetOption(permissions, option.UUID)
}

func (s *OptionService) DeleteOption(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteOption(ctx, permissions, id)
}

func (s *OptionService) checkQuestion(option *models.Option) error {
	ok, err := s.Repo.NextQuestionInCase(option)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNextQuestionNotInCase
	}
	return nil
}
