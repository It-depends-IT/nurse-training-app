package services

import (
	"backend/cms/repositories"
)

type UserService struct {
	Repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{
		Repo: repo,
	}
}

func (s *UserService) GetUsers() (interface{}, error) {
	return s.Repo.GetUsers()
}

func (s *UserService) GetUser(id string) (interface{}, error) {
	return s.Repo.GetUser(id)
}
