package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *CompanyDepartmentService) GetCompanyDepartments(permissions rbac.Permissions) ([]models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartments(permissions)
}

func (s *CompanyDepartmentService) GetCompanyDepartment(permissions rbac.Permissions, id uuid.UUID) (models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartment(permissions, id)
}

func (s *CompanyDepartmentService) CreateCompanyDepartment(permissions rbac.Permissions, department *models.CompanyDepartment) error {
	return s.Repo.CreateCompanyDepartment(permissions, department)
}

func (s *CompanyDepartmentService) UpdateCompanyDepartment(permissions rbac.Permissions, department *models.CompanyDepartment) error {
	return s.Repo.UpdateCompanyDepartment(permissions, department)
}

func (s *CompanyDepartmentService) DeleteCompanyDepartment(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCompanyDepartment(permissions, id)
}
