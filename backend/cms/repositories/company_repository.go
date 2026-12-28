package repositories

import (
	"backend/shared/models"
	"context"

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

func (repo *CompanyRepository) CreateCompany(ctx context.Context, company *models.Company) error {
	return repo.DB.WithContext(ctx).Create(company).Error
}

func (repo *CompanyRepository) UpdateCompany(ctx context.Context, company *models.Company) error {
	return updateAll(repo.DB.WithContext(ctx), company)
}

func (repo *CompanyRepository) DeleteCompany(ctx context.Context, id uuid.UUID) error {
	return deleteWhere(repo.DB.WithContext(ctx), &models.Company{}, "uuid = ?", id)
}
