package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *UserDepartmentService) GetUserDepartments(permissions rbac.Permissions) ([]models.UserDepartment, error) {
	return s.Repo.GetUserDepartments(permissions)
}

func (s *UserDepartmentService) GetUserDepartmentByID(permissions rbac.Permissions, userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	return s.Repo.GetUserDepartmentByID(permissions, userID, departmentID)
}

func (s *UserDepartmentService) CreateUserDepartment(permissions rbac.Permissions, department *models.UserDepartment) error {
	return s.Repo.CreateUserDepartment(permissions, department)
}

func (s *UserDepartmentService) DeleteUserDepartment(permissions rbac.Permissions, userID, departmentID uuid.UUID) error {
	return s.Repo.DeleteUserDepartment(permissions, userID, departmentID)
}
