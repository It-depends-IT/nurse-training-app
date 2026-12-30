package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
)

type UserCaseProgressService struct {
	Repo *repositories.UserCaseProgressRepository
}

func NewUserCaseProgressService(repo *repositories.UserCaseProgressRepository) *UserCaseProgressService {
	return &UserCaseProgressService{
		Repo: repo,
	}
}

func (s *UserCaseProgressService) GetUserCaseProgress(permissions rbac.Permissions, params *dto.GetUserCaseProgressParams) ([]models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgress(permissions, params)
}

func (s *UserCaseProgressService) GetUserCaseProgressByID(permissions rbac.Permissions, userID, caseID uuid.UUID) (models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgressByID(permissions, userID, caseID)
}

func (s *UserCaseProgressService) CreateUserCaseProgress(ctx context.Context, permissions rbac.Permissions, progress *models.UserCaseProgress) (models.UserCaseProgress, error) {
	if err := s.checkQuestion(progress); err != nil {
		return models.UserCaseProgress{}, err
	}
	if err := s.Repo.CreateUserCaseProgress(ctx, permissions, progress); err != nil {
		return models.UserCaseProgress{}, err
	}

	return s.Repo.GetUserCaseProgressByID(permissions, progress.UserUUID, progress.CaseUUID)
}

func (s *UserCaseProgressService) UpdateUserCaseProgress(ctx context.Context, permissions rbac.Permissions, progress *models.UserCaseProgress) (models.UserCaseProgress, error) {
	if err := s.checkQuestion(progress); err != nil {
		return models.UserCaseProgress{}, err
	}
	if err := s.Repo.UpdateUserCaseProgress(ctx, permissions, progress); err != nil {
		return models.UserCaseProgress{}, err
	}

	return s.Repo.GetUserCaseProgressByID(permissions, progress.UserUUID, progress.CaseUUID)
}

func (s *UserCaseProgressService) DeleteUserCaseProgress(ctx context.Context, permissions rbac.Permissions, userID, caseID uuid.UUID) error {
	return s.Repo.DeleteUserCaseProgress(ctx, permissions, userID, caseID)
}

func (s *UserCaseProgressService) checkQuestion(progress *models.UserCaseProgress) error {
	ok, err := s.Repo.CurrentQuestionInCase(progress)
	if err != nil {
		return err
	}
	if !ok {
		return ErrCurrentQuestionNotInCase
	}
	return nil
}
