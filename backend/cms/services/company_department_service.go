package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
)

type CompanyDepartmentService struct {
	Repo *repositories.CompanyDepartmentRepository
}

func NewCompanyDepartmentService(repo *repositories.CompanyDepartmentRepository) *CompanyDepartmentService {
	return &CompanyDepartmentService{
		Repo: repo,
	}
}

func (s *CompanyDepartmentService) GetCompanyDepartments(permissions rbac.Permissions, params *dto.GetCompanyDepartmentsParams) ([]models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartments(permissions, params)
}

func (s *CompanyDepartmentService) GetCompanyDepartment(permissions rbac.Permissions, id uuid.UUID) (models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartment(permissions, id)
}

func (s *CompanyDepartmentService) CreateCompanyDepartment(ctx context.Context, permissions rbac.Permissions, department *models.CompanyDepartment) (models.CompanyDepartment, error) {
	if err := s.Repo.CreateCompanyDepartment(ctx, permissions, department); err != nil {
		return models.CompanyDepartment{}, err
	}

	return s.Repo.GetCompanyDepartment(permissions, department.UUID)
}

func (s *CompanyDepartmentService) UpdateCompanyDepartment(ctx context.Context, permissions rbac.Permissions, department *models.CompanyDepartment) (models.CompanyDepartment, error) {
	if err := s.Repo.UpdateCompanyDepartment(ctx, permissions, department); err != nil {
		return models.CompanyDepartment{}, err
	}

	return s.Repo.GetCompanyDepartment(permissions, department.UUID)
}

func (s *CompanyDepartmentService) DeleteCompanyDepartment(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCompanyDepartment(ctx, permissions, id)
}
