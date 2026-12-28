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

func (repo *CertificateRepository) GetUncertifiedCompletedUserIDs(moduleId uuid.UUID) ([]uuid.UUID, error) {
	userIds := []uuid.UUID{}

	moduleCases := repo.DB.Model(&models.Case{}).
		Select("1").
		Where("cases.module_uuid = ?", moduleId).
		Where("cases.status = ?", enums.ContentStatusPublished)

	unpassedCases := repo.DB.Model(&models.Case{}).
		Select("1").
		Joins("LEFT JOIN user_case_progress ON user_case_progress.case_uuid = cases.uuid "+
			"AND user_case_progress.user_uuid = user_departments.user_uuid AND user_case_progress.status = ? "+
			"AND user_case_progress.deleted_at IS NULL AND NOT EXISTS (?)",
			enums.CaseStatusCompleted, passedBeforeExpiry(repo.DB, moduleId)).
		Where("cases.module_uuid = ?", moduleId).
		Where("cases.status = ?", enums.ContentStatusPublished).
		Where("user_case_progress.case_uuid IS NULL")

	certificates := repo.DB.Model(&models.ModuleCertificate{}).
		Select("1").
		Where("module_certificates.user_uuid = user_departments.user_uuid").
		Where("module_certificates.module_uuid = ?", moduleId).
		Where("module_certificates.renewed_at IS NULL").
		Where("module_certificates.expires_at IS NULL OR module_certificates.expires_at > ?", time.Now().UTC())

	err := repo.DB.Model(&models.UserDepartment{}).
		Select("user_departments.user_uuid").
		Joins("JOIN modules ON modules.department_uuid = user_departments.department_uuid AND modules.deleted_at IS NULL").
		Joins("JOIN users ON users.uuid = user_departments.user_uuid AND users.deleted_at IS NULL").
		Where("modules.uuid = ?", moduleId).
		Where("users.status <> ?", enums.UserStatusInactive).
		Where("EXISTS (?)", moduleCases).
		Where("NOT EXISTS (?)", unpassedCases).
		Where("NOT EXISTS (?)", certificates).
		Pluck("user_departments.user_uuid", &userIds).Error

	return userIds, err
}

func passedBeforeExpiry(db *gorm.DB, moduleId uuid.UUID) *gorm.DB {
	return db.Model(&models.ModuleCertificate{}).
		Select("1").
		Where("module_certificates.user_uuid = user_case_progress.user_uuid").
		Where("module_certificates.module_uuid = ?", moduleId).
		Where("module_certificates.renewed_at IS NULL").
		Where("module_certificates.expires_at <= ?", time.Now().UTC()).
		Where("COALESCE(user_case_progress.completed_at, user_case_progress.updated_at) <= module_certificates.expires_at")
}

func (repo *CertificateRepository) CreateCertificate(ctx context.Context, certificate *models.ModuleCertificate) (bool, error) {
	created := false
	err := repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		renewed := tx.Model(&models.ModuleCertificate{}).
			Where("user_uuid = ? AND module_uuid = ?", certificate.UserUUID, certificate.ModuleUUID).
			Where("renewed_at IS NULL AND expires_at <= ?", certificate.IssuedAt).
			Update("renewed_at", certificate.IssuedAt)
		if renewed.Error != nil {
			return renewed.Error
		}

		res := tx.Omit(clause.Associations).Clauses(clause.OnConflict{
			Columns:     []clause.Column{{Name: "user_uuid"}, {Name: "module_uuid"}},
			TargetWhere: clause.Where{Exprs: []clause.Expression{clause.Expr{SQL: "renewed_at IS NULL"}}},
			DoNothing:   true,
		}).Create(certificate)
		created = res.RowsAffected == 1
		return res.Error
	})

	return created && err == nil, err
}

func (repo *CertificateRepository) MarkCertificateQueued(ctx context.Context, id uuid.UUID, queuedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.ModuleCertificate{}).Where("uuid = ?", id).Update("queued_at", queuedAt).Error
}
