package services

import (
	"backend/cms/repositories"
	"backend/shared/models"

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

func (s *UserCaseProgressService) GetUserCaseProgress() ([]models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgress()
}

func (s *UserCaseProgressService) GetUserCaseProgressByID(userID, caseID uuid.UUID) (models.UserCaseProgress, error) {
	return s.Repo.GetUserCaseProgressByID(userID, caseID)
}

func (s *UserCaseProgressService) CreateUserCaseProgress(progress *models.UserCaseProgress) error {
	return s.Repo.CreateUserCaseProgress(progress)
}

func (s *UserCaseProgressService) UpdateUserCaseProgress(progress *models.UserCaseProgress) error {
	return s.Repo.UpdateUserCaseProgress(progress)
}

func (s *UserCaseProgressService) DeleteUserCaseProgress(userID, caseID uuid.UUID) error {
	return s.Repo.DeleteUserCaseProgress(userID, caseID)
}
