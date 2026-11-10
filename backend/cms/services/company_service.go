package services

import (
	"backend/cms/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type CompanyService struct {
	Repo *repositories.CompanyRepository
}

func NewCompanyService(repo *repositories.CompanyRepository) *CompanyService {
	return &CompanyService{
		Repo: repo,
	}
}

func (s *CompanyService) GetCompanies() ([]models.Company, error) {
	return s.Repo.GetCompanies()
}

func (s *CompanyService) GetCompany(id uuid.UUID) (models.Company, error) {
	return s.Repo.GetCompany(id)
}

func (s *CompanyService) CreateCompany(company *models.Company) error {
	return s.Repo.CreateCompany(company)
}

func (s *CompanyService) UpdateCompany(company *models.Company) error {
	return s.Repo.UpdateCompany(company)
}

func (s *CompanyService) DeleteCompany(id uuid.UUID) error {
	return s.Repo.DeleteCompany(id)
}
