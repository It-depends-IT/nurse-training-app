package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"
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

func (repo *CompanyBrandingRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "company_uuid", companyUUIDs)
}

func (repo *CompanyBrandingRepository) CheckReferences(permissions rbac.Permissions, branding *models.CompanyBranding) error {
	return checkInCompany(repo.DB, permissions, ref(companyUUIDs, &branding.CompanyUUID))
}

func (repo *CompanyBrandingRepository) LogoInCompany(branding *models.CompanyBranding) (bool, error) {
	if branding.LogoAssetUUID == nil {
		return true, nil
	}

	var count int64
	err := repo.DB.Model(&models.Asset{}).
		Where("uuid = ?", *branding.LogoAssetUUID).
		Where("company_uuid = ?", branding.CompanyUUID).
		Count(&count).Error

	return count > 0, err
}

func (repo *CompanyBrandingRepository) GetCompanyBrandings(permissions rbac.Permissions) ([]models.CompanyBranding, error) {
	brandings := []models.CompanyBranding{}

	err := repo.scoped(permissions).Preload("LogoAsset").Find(&brandings).Error

	return brandings, err
}

func (repo *CompanyBrandingRepository) GetCompanyBranding(permissions rbac.Permissions, id uuid.UUID) (models.CompanyBranding, error) {
	var branding models.CompanyBranding

	err := repo.scoped(permissions).Preload("LogoAsset").First(&branding, "uuid = ?", id).Error

	return branding, err
}

func (repo *CompanyBrandingRepository) CreateCompanyBranding(ctx context.Context, branding *models.CompanyBranding) error {
	return repo.DB.WithContext(ctx).Create(branding).Error
}

func (repo *CompanyBrandingRepository) UpdateCompanyBranding(ctx context.Context, permissions rbac.Permissions, branding *models.CompanyBranding) error {
	return updateAll(repo.scoped(permissions).WithContext(ctx), branding)
}

func (repo *CompanyBrandingRepository) DeleteCompanyBranding(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.CompanyBranding{}, "uuid = ?", id)
}
