package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"errors"

	"github.com/google/uuid"
)

var ErrCompanyChange = errors.New("users can't move to another company")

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
	existing, err := s.Repo.GetUser(permissions, user.UUID)
	if err != nil {
		return err
	}
	if existing.CompanyUUID != user.CompanyUUID {
		return ErrCompanyChange
	}

	return s.Repo.UpdateUser(permissions, user)
}

func (s *UserService) DeleteUser(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteUser(permissions, id)
}
