package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type UserDepartmentService struct {
	Repo *repositories.UserDepartmentRepository
}

func NewUserDepartmentService(repo *repositories.UserDepartmentRepository) *UserDepartmentService {
	return &UserDepartmentService{
		Repo: repo,
	}
}

func (s *UserDepartmentService) GetUserDepartments() (any, error) {
	return s.Repo.GetUserDepartments()
}

func (s *UserDepartmentService) GetUserDepartmentByID(userID, departmentID string) (any, error) {
	return s.Repo.GetUserDepartmentByID(userID, departmentID)
}

func (s *UserDepartmentService) CreateUserDepartment(department *models.UserDepartment) error {
	return s.Repo.CreateUserDepartment(department)
}

func (s *UserDepartmentService) UpdateUserDepartment(department *models.UserDepartment) error {
	return s.Repo.UpdateUserDepartment(department)
}

func (s *UserDepartmentService) DeleteUserDepartment(userID, departmentID string) error {
	return s.Repo.DeleteUserDepartment(userID, departmentID)
}
