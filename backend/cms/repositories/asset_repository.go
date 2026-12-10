package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"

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
	if err := checkInCompany(repo.DB, permissions, ref(companyUUIDs, &companyId)); err != nil {
		return err
	}

	var count int64
	if err := repo.DB.Model(&models.Company{}).Where("uuid = ?", companyId).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrForeignKeyViolated
	}
	return nil
}

func (repo *AssetRepository) GetAssets(permissions rbac.Permissions) ([]models.Asset, error) {
	assets := []models.Asset{}

	err := repo.scoped(permissions).Order("created DESC").Find(&assets).Error

	return assets, err
}

func (repo *AssetRepository) GetAsset(permissions rbac.Permissions, id uuid.UUID) (models.Asset, error) {
	var asset models.Asset

	err := repo.scoped(permissions).First(&asset, "uuid = ?", id).Error

	return asset, err
}

func (repo *AssetRepository) CreateAsset(asset *models.Asset) error {
	return repo.DB.Omit(clause.Associations).Create(asset).Error
}

func (repo *AssetRepository) UpdateAssetFile(permissions rbac.Permissions, asset *models.Asset) error {
	res := repo.scoped(permissions).Model(&models.Asset{}).Where("uuid = ?", asset.UUID).Updates(map[string]any{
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

func (repo *AssetRepository) DeleteAsset(permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions), &models.Asset{}, "uuid = ?", id)
}
