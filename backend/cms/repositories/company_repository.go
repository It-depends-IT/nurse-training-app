package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyRepository struct {
	DB *gorm.DB
}

func NewCompanyRepository(db *gorm.DB) *CompanyRepository {
	return &CompanyRepository{
		DB: db,
	}
}

func (repo *CompanyRepository) GetCompanies() ([]models.Company, error) {
	companies := make([]models.Company, 0)

	err := repo.DB.Find(&companies).Error

	return companies, err
}

func (repo *CompanyRepository) GetCompany(id uuid.UUID) (models.Company, error) {
	var company models.Company

	err := repo.DB.First(&company, "uuid = ?", id).Error

	return company, err
}

func (repo *CompanyRepository) DomainTaken(company *models.Company) (bool, error) {
	if company.Domain == nil || *company.Domain == "" {
		return false, nil
	}

	var count int64
	err := repo.DB.Model(&models.Company{}).
		Where("lower(domain) = lower(?)", *company.Domain).
		Where("uuid <> ?", company.UUID).
		Count(&count).Error

	return count > 0, err
}

func (repo *CompanyRepository) CreateCompany(company *models.Company) error {
	return repo.DB.Create(company).Error
}

func (repo *CompanyRepository) UpdateCompany(company *models.Company) error {
	return updateAll(repo.DB, company)
}

func (repo *CompanyRepository) DeleteCompany(id uuid.UUID) error {
	return deleteWhere(repo.DB, &models.Company{}, "uuid = ?", id)
}
