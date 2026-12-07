package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"errors"
	"time"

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
	// The admin vouches for the email address, like for the default roles the user gets.
	now := time.Now().UTC()
	user.EmailVerifiedAt = &now

	return s.Repo.CreateUser(permissions, user)
}

func (s *UserService) UpdateUser(permissions rbac.Permissions, user *models.User) (models.User, error) {
	existing, err := s.Repo.GetUser(permissions, user.UUID)
	if err != nil {
		return models.User{}, err
	}
	if existing.CompanyUUID != user.CompanyUUID {
		return models.User{}, ErrCompanyChange
	}

	if err := s.Repo.UpdateUser(permissions, user); err != nil {
		return models.User{}, err
	}

	return s.Repo.GetUser(permissions, user.UUID)
}

func (s *UserService) DeleteUser(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteUser(permissions, id)
}
