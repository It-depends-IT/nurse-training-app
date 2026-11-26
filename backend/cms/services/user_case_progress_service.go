package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *UserCaseProgressService) GetUserCaseProgress(permissions rbac.Permissions) ([]models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgress(permissions)
}

func (s *UserCaseProgressService) GetUserCaseProgressByID(permissions rbac.Permissions, userID, caseID uuid.UUID) (models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgressByID(permissions, userID, caseID)
}

func (s *UserCaseProgressService) CreateUserCaseProgress(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	return s.Repo.CreateUserCaseProgress(permissions, progress)
}

func (s *UserCaseProgressService) UpdateUserCaseProgress(permissions rbac.Permissions, progress *models.UserCaseProgress) error {
	return s.Repo.UpdateUserCaseProgress(permissions, progress)
}

func (s *UserCaseProgressService) DeleteUserCaseProgress(permissions rbac.Permissions, userID, caseID uuid.UUID) error {
	return s.Repo.DeleteUserCaseProgress(permissions, userID, caseID)
}
