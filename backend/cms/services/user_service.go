package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
)

type UserService struct {
	Repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{
		Repo: repo,
	}
}

func (s *UserService) GetUsers(permissions rbac.Permissions) ([]models.User, error) {
	return s.Repo.GetUsers(permissions)
}

func (s *UserService) GetUser(permissions rbac.Permissions, id uuid.UUID) (models.User, error) {
	return s.Repo.GetUser(permissions, id)
}

func (s *UserService) CreateUser(permissions rbac.Permissions, user *models.User) error {
	return s.Repo.CreateUser(permissions, user)
}

func (s *UserService) UpdateUser(permissions rbac.Permissions, user *models.User) error {
	return s.Repo.UpdateUser(permissions, user)
}

func (s *UserService) DeleteUser(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteUser(permissions, id)
}
