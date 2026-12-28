package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrCompanyChange = errors.New("users can't move to another company")
	ErrEmailTaken    = errors.New("a user with this email address already exists")
)

type UserService struct {
	Repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{
		Repo: repo,
	}
}

func (s *UserService) GetUsers(permissions rbac.Permissions, params *dto.GetUsersParams) ([]models.User, error) {
	return s.Repo.GetUsers(permissions, params)
}

func (s *UserService) GetUser(permissions rbac.Permissions, id uuid.UUID) (models.User, error) {
	return s.Repo.GetUser(permissions, id)
}

func (s *UserService) CreateUser(ctx context.Context, permissions rbac.Permissions, user *models.User) (models.User, error) {
	if err := s.checkEmail(user); err != nil {
		return models.User{}, err
	}

	// The admin vouches for the email address, like for the default roles the user gets.
	now := time.Now().UTC()
	user.EmailVerifiedAt = &now

	if err := s.Repo.CreateUser(ctx, permissions, user); err != nil {
		return models.User{}, err
	}

	return s.Repo.GetUser(permissions, user.UUID)
}

func (s *UserService) UpdateUser(ctx context.Context, permissions rbac.Permissions, user *models.User) (models.User, error) {
	existing, err := s.Repo.GetUser(permissions, user.UUID)
	if err != nil {
		return models.User{}, err
	}
	if existing.CompanyUUID != user.CompanyUUID {
		return models.User{}, ErrCompanyChange
	}
	if err := s.checkEmail(user); err != nil {
		return models.User{}, err
	}

	if err := s.Repo.UpdateUser(ctx, permissions, user); err != nil {
		return models.User{}, err
	}

	return s.Repo.GetUser(permissions, user.UUID)
}

func (s *UserService) DeleteUser(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteUser(ctx, permissions, id)
}

func (s *UserService) checkEmail(user *models.User) error {
	taken, err := s.Repo.EmailTaken(user)
	if err != nil {
		return err
	}
	if taken {
		return ErrEmailTaken
	}
	return nil
}
