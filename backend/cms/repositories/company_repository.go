package repositories

import (
	"backend/shared/models"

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
	var companies []models.Company

	err := repo.DB.Find(&companies).Error

	return companies, err
}

func (repo *CompanyRepository) GetCompany(id string) (models.Company, error) {
	var company models.Company

	err := repo.DB.First(&company, id).Error

	return company, err
}

func (repo *CompanyRepository) CreateCompany(company *models.Company) error {
	return repo.DB.Create(company).Error
}

func (repo *CompanyRepository) UpdateCompany(company *models.Company) error {
	return repo.DB.Save(company).Error
}

func (repo *CompanyRepository) DeleteCompany(id string) error {
	return repo.DB.Delete(&models.Company{}, id).Error
}
