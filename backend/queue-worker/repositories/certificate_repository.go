package repositories

import (
	"backend/shared/models"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CertificateRepository struct {
	DB *gorm.DB
}

func NewCertificateRepository(db *gorm.DB) *CertificateRepository {
	return &CertificateRepository{
		DB: db,
	}
}

func (repo *CertificateRepository) GetCertificate(id uuid.UUID) (models.ModuleCertificate, error) {
	var certificate models.ModuleCertificate

	err := repo.DB.Preload("Asset").
		Preload("User").
		Preload("Module.Department.Company").
		Where("uuid = ?", id).
		First(&certificate).Error

	return certificate, err
}

func (repo *CertificateRepository) CreateCertificateAsset(id uuid.UUID, asset *models.Asset) error {
	return repo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(asset).Error; err != nil {
			return err
		}

		return tx.Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("asset_uuid", asset.UUID).Error
	})
}

func (repo *CertificateRepository) MarkCertificateSent(id uuid.UUID, sentAt time.Time) error {
	return repo.DB.Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}
