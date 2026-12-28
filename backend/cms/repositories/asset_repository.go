package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AssetRepository struct {
	DB *gorm.DB
}

func NewAssetRepository(db *gorm.DB) *AssetRepository {
	return &AssetRepository{
		DB: db,
	}
}

func (repo *AssetRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB.Where("company_uuid IS NOT NULL"), permissions, "company_uuid", companyUUIDs)
}

func (repo *AssetRepository) CheckCompany(permissions rbac.Permissions, companyId uuid.UUID) error {
	return checkInCompany(repo.DB, permissions, ref(companyUUIDs, &companyId))
}

func (repo *AssetRepository) GetAssets(permissions rbac.Permissions) ([]models.Asset, error) {
	assets := []models.Asset{}

	err := repo.scoped(permissions).Order("created_at DESC").Find(&assets).Error

	return assets, err
}

func (repo *AssetRepository) GetAsset(permissions rbac.Permissions, id uuid.UUID) (models.Asset, error) {
	var asset models.Asset

	err := repo.scoped(permissions).First(&asset, "uuid = ?", id).Error

	return asset, err
}

func (repo *AssetRepository) CreateAsset(ctx context.Context, asset *models.Asset) error {
	return repo.DB.WithContext(ctx).Omit(clause.Associations).Create(asset).Error
}

func (repo *AssetRepository) UpdateAssetFile(ctx context.Context, permissions rbac.Permissions, asset *models.Asset) error {
	res := repo.scoped(permissions).WithContext(ctx).Model(&models.Asset{}).Where("uuid = ?", asset.UUID).Updates(map[string]any{
		"collection": asset.Collection,
		"filename":   asset.Filename,
		"path":       asset.Path,
		"mimetype":   asset.Mimetype,
		"size":       asset.Size,
	})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (repo *AssetRepository) DeleteAsset(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.Asset{}, "uuid = ?", id)
}
