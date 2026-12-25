package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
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

func (repo *CertificateRepository) GetCertificates(userId uuid.UUID) ([]models.ModuleCertificate, error) {
	certificates := []models.ModuleCertificate{}

	err := repo.DB.Preload("Module").Where("user_uuid = ?", userId).Order("issued_at DESC").Find(&certificates).Error

	return certificates, err
}

func (repo *CertificateRepository) GetCertificate(userId uuid.UUID, id uuid.UUID) (models.ModuleCertificate, error) {
	var certificate models.ModuleCertificate

	err := repo.DB.Preload("Module").Where("user_uuid = ?", userId).Where("uuid = ?", id).First(&certificate).Error

	return certificate, err
}

func (repo *CertificateRepository) GetCertificateWithAsset(userId uuid.UUID, id uuid.UUID) (models.ModuleCertificate, error) {
	var certificate models.ModuleCertificate

	err := repo.DB.Preload("Asset").Where("user_uuid = ?", userId).Where("uuid = ?", id).First(&certificate).Error

	return certificate, err
}

func (repo *CertificateRepository) IsModuleCompleted(userId uuid.UUID, moduleId uuid.UUID) (bool, error) {
	var counts struct {
		Total     int64
		Completed int64
	}

	err := repo.DB.Model(&models.Case{}).
		Select("COUNT(cases.uuid) AS total, COUNT(user_case_progress.case_uuid) AS completed").
		Joins("LEFT JOIN user_case_progress ON user_case_progress.case_uuid = cases.uuid "+
			"AND user_case_progress.user_uuid = ? AND user_case_progress.status = ? "+
			"AND user_case_progress.deleted_at IS NULL", userId, enums.CaseStatusCompleted).
		Where("cases.module_uuid = ?", moduleId).
		Where("cases.status = ?", enums.ContentStatusPublished).
		Scan(&counts).Error

	return counts.Total > 0 && counts.Completed == counts.Total, err
}

func (repo *CertificateRepository) CreateCertificate(ctx context.Context, certificate *models.ModuleCertificate) (bool, error) {
	res := repo.DB.WithContext(ctx).Omit(clause.Associations).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_uuid"}, {Name: "module_uuid"}},
		DoNothing: true,
	}).Create(certificate)

	return res.RowsAffected == 1, res.Error
}

func (repo *CertificateRepository) MarkCertificateQueued(ctx context.Context, id uuid.UUID, queuedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("queued_at", queuedAt).Error
}
