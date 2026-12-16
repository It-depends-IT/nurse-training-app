package repositories

import (
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CompanyBrandingRepository struct {
	DB *gorm.DB
}

func NewCompanyBrandingRepository(db *gorm.DB) *CompanyBrandingRepository {
	return &CompanyBrandingRepository{
		DB: db,
	}
}

// GetCompanyBranding retrieve branding for certificate styling
func (repo *CompanyBrandingRepository) GetCompanyBranding(ctx context.Context, companyId uuid.UUID) (*models.CompanyBranding, error) {
	var brandings []models.CompanyBranding

	err := repo.DB.WithContext(ctx).
		Preload("LogoAsset").
		Where("company_uuid = ?", companyId).
		Limit(1).
		Find(&brandings).Error
	if err != nil || len(brandings) == 0 {
		return nil, err
	}

	return &brandings[0], nil
}
