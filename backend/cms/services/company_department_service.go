package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
)

type CompanyDepartmentService struct {
	Repo *repositories.CompanyDepartmentRepository
}

func NewCompanyDepartmentService(repo *repositories.CompanyDepartmentRepository) *CompanyDepartmentService {
	return &CompanyDepartmentService{
		Repo: repo,
	}
}

func (s *CompanyDepartmentService) GetCompanyDepartments() (any, error) {
	return s.Repo.GetCompanyDepartments()
}

func (s *CompanyDepartmentService) GetCompanyDepartment(id string) (any, error) {
	return s.Repo.GetCompanyDepartment(id)
}

func (s *CompanyDepartmentService) CreateCompanyDepartment(department *models.CompanyDepartment) error {
	return s.Repo.CreateCompanyDepartment(department)
}

func (s *CompanyDepartmentService) UpdateCompanyDepartment(department *models.CompanyDepartment) error {
	return s.Repo.UpdateCompanyDepartment(department)
}

func (s *CompanyDepartmentService) DeleteCompanyDepartment(id string) error {
	return s.Repo.DeleteCompanyDepartment(id)
}
