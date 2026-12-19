package repositories

import (
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CertificateRepository struct {
	DB *gorm.DB
}

func NewCertificateRepository(db *gorm.DB) *CertificateRepository {
	return &CertificateRepository{
		DB: db,
	}
}

func (repo *CertificateRepository) GetCertificate(ctx context.Context, id uuid.UUID) (models.ModuleCertificate, error) {
	var certificate models.ModuleCertificate

	err := repo.DB.WithContext(ctx).
		Preload("Asset").
		Preload("User.Company").
		Preload("Module.Department.Company").
		Where("uuid = ?", id).
		First(&certificate).Error

	return certificate, err
}

func (repo *CertificateRepository) CreateCertificateAsset(ctx context.Context, id uuid.UUID, asset *models.Asset) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(asset).Error; err != nil {
			return err
		}

		return tx.Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("asset_uuid", asset.UUID).Error
	})
}

func (repo *CertificateRepository) MarkCertificateSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}

func (repo *CertificateRepository) GetPendingCertificates(
	ctx context.Context,
	issuedAfter time.Time,
	issuedBefore time.Time,
	queuedBefore time.Time,
	limit int,
) ([]models.ModuleCertificate, error) {
	certificates := []models.ModuleCertificate{}

	err := repo.DB.WithContext(ctx).
		Select("uuid", "user_uuid", "module_uuid", "queued_at").
		Where("sent_at IS NULL").
		Where("issued_at > ? AND issued_at <= ?", issuedAfter, issuedBefore).
		Where("queued_at IS NULL OR queued_at <= ?", queuedBefore).
		Order("issued_at").
		Limit(limit).
		Find(&certificates).Error

	return certificates, err
}

func (repo *CertificateRepository) ClaimCertificate(ctx context.Context, certificate models.ModuleCertificate, queuedAt time.Time) (bool, error) {
	res := repo.DB.WithContext(ctx).Model(&models.ModuleCertificate{}).
		Where("uuid = ?", certificate.UUID).
		Where(queuedAtIs(certificate.QueuedAt)).
		Update("queued_at", queuedAt)

	return res.RowsAffected == 1, res.Error
}

func (repo *CertificateRepository) ReleaseCertificate(ctx context.Context, certificate models.ModuleCertificate, claimedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.ModuleCertificate{}).
		Where("uuid = ?", certificate.UUID).
		Where("queued_at = ?", claimedAt).
		Update("queued_at", certificate.QueuedAt).Error
}

func queuedAtIs(queuedAt *time.Time) clause.Expr {
	if queuedAt == nil {
		return gorm.Expr("queued_at IS NULL")
	}
	return gorm.Expr("queued_at = ?", *queuedAt)
}
