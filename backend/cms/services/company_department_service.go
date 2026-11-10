package services

import (
	"backend/cms/repositories"
	"backend/shared/models"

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

func (s *CompanyDepartmentService) GetCompanyDepartments() ([]models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartments()
}

func (s *CompanyDepartmentService) GetCompanyDepartment(id uuid.UUID) (models.CompanyDepartment, error) {
	return s.Repo.GetCompanyDepartment(id)
}

func (s *CompanyDepartmentService) CreateCompanyDepartment(department *models.CompanyDepartment) error {
	return s.Repo.CreateCompanyDepartment(department)
}

func (s *CompanyDepartmentService) UpdateCompanyDepartment(department *models.CompanyDepartment) error {
	return s.Repo.UpdateCompanyDepartment(department)
}

func (s *CompanyDepartmentService) DeleteCompanyDepartment(id uuid.UUID) error {
	return s.Repo.DeleteCompanyDepartment(id)
}
