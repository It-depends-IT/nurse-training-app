package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

func (s *UserDepartmentService) GetUserDepartments(permissions rbac.Permissions, params *dto.GetUserDepartmentsParams) ([]models.UserDepartment, error) {
	return s.Repo.GetUserDepartments(permissions, params)
}

func (s *UserDepartmentService) GetUserDepartmentByID(permissions rbac.Permissions, userID, departmentID uuid.UUID) (models.UserDepartment, error) {
	return s.Repo.GetUserDepartmentByID(permissions, userID, departmentID)
}

func (s *UserDepartmentService) CreateUserDepartment(ctx context.Context, permissions rbac.Permissions, department *models.UserDepartment) (models.UserDepartment, error) {
	if err := s.Repo.CheckReferences(permissions, department); err != nil {
		return models.UserDepartment{}, err
	}
	sameCompany, err := s.Repo.InSameCompany(department)
	if err != nil {
		return models.UserDepartment{}, err
	}
	if !sameCompany {
		return models.UserDepartment{}, ErrDepartmentNotInUserCompany
	}
	if err := s.Repo.CreateUserDepartment(ctx, permissions, department); err != nil {
		return models.UserDepartment{}, err
	}

	return s.Repo.GetUserDepartmentByID(permissions, department.UserUUID, department.DepartmentUUID)
}

func (s *UserDepartmentService) DeleteUserDepartment(ctx context.Context, permissions rbac.Permissions, userID, departmentID uuid.UUID) error {
	return s.Repo.DeleteUserDepartment(ctx, permissions, userID, departmentID)
}
