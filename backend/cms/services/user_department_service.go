package services

import (
	"backend/cms/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type UserDepartmentService struct {
	Repo *repositories.UserDepartmentRepository
}

func NewUserDepartmentService(repo *repositories.UserDepartmentRepository) *UserDepartmentService {
	return &UserDepartmentService{
		Repo: repo,
	}
}

func (s *UserDepartmentService) GetUserDepartments() ([]models.UserDepartment, error) {
	return s.Repo.GetUserDepartments()
}

func (s *UserDepartmentService) GetUserDepartmentByID(userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	return s.Repo.GetUserDepartmentByID(userID, departmentID)
}

func (s *UserDepartmentService) CreateUserDepartment(department *models.UserDepartment) error {
	return s.Repo.CreateUserDepartment(department)
}

func (s *UserDepartmentService) DeleteUserDepartment(userID, departmentID uuid.UUID) error {
	return s.Repo.DeleteUserDepartment(userID, departmentID)
}
