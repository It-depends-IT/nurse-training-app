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
	if err := s.checkDomain(company); err != nil {
		return err
	}

	return s.Repo.CreateCompany(company)
}

func (s *CompanyService) UpdateCompany(company *models.Company) (models.Company, error) {
	if err := s.checkDomain(company); err != nil {
		return models.Company{}, err
	}
	if err := s.Repo.UpdateCompany(company); err != nil {
		return models.Company{}, err
	}

	return s.Repo.GetCompany(company.UUID)
}

func (s *CompanyService) DeleteCompany(id uuid.UUID) error {
	return s.Repo.DeleteCompany(id)
}

func (s *CompanyService) checkDomain(company *models.Company) error {
	taken, err := s.Repo.DomainTaken(company)
	if err != nil {
		return err
	}
	if taken {
		return ErrDomainTaken
	}
	return nil
}
