package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EmailVerificationRepository struct {
	DB *gorm.DB
}

func NewEmailVerificationRepository(db *gorm.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{
		DB: db,
	}
}

func (repo *EmailVerificationRepository) HasEmailVerificationSince(ctx context.Context, userId uuid.UUID, since time.Time) (bool, error) {
	var count int64

	err := repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).
		Where("user_uuid = ?", userId).
		Where("created > ?", since).
		Count(&count).Error

	return count > 0, err
}

func (repo *EmailVerificationRepository) CreateEmailVerification(ctx context.Context, verification *models.EmailVerification) error {
	return repo.DB.WithContext(ctx).Omit(clause.Associations).Create(verification).Error
}

func (repo *EmailVerificationRepository) GetValidEmailVerification(ctx context.Context, tokenHash string, now time.Time) (models.EmailVerification, error) {
	var verification models.EmailVerification

	err := repo.DB.WithContext(ctx).Where("token_hash = ?", tokenHash).
		Where("used_at IS NULL").
		Where("expires_at > ?", now).
		First(&verification).Error

	return verification, err
}

func (repo *EmailVerificationRepository) UseEmailVerification(ctx context.Context, verification models.EmailVerification, usedAt time.Time) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.EmailVerification{}).
			Where("uuid = ?", verification.UUID).
			Where("used_at IS NULL").
			Update("used_at", usedAt)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Model(&models.EmailVerification{}).
			Where("user_uuid = ?", verification.UserUUID).
			Where("used_at IS NULL").
			Update("used_at", usedAt).Error; err != nil {
			return err
		}

		res = tx.Model(&models.User{}).
			Where("uuid = ?", verification.UserUUID).
			Where("email_verified_at IS NULL").
			Update("email_verified_at", usedAt)
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}

		var user models.User
		if err := tx.First(&user, "uuid = ?", verification.UserUUID).Error; err != nil {
			return err
		}

		return rbac.AssignDefaultRoles(tx, user)
	})
}

func (repo *EmailVerificationRepository) MarkEmailVerificationQueued(ctx context.Context, id uuid.UUID, queuedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).Where("uuid = ?", id).Update("queued_at", queuedAt).Error
}
