package repositories

import (
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EmailVerificationRepository struct {
	DB *gorm.DB
}

func NewEmailVerificationRepository(db *gorm.DB) *EmailVerificationRepository {
	return &EmailVerificationRepository{
		DB: db,
	}
}

func (repo *EmailVerificationRepository) GetEmailVerification(ctx context.Context, id uuid.UUID) (models.EmailVerification, error) {
	var verification models.EmailVerification

	err := repo.DB.WithContext(ctx).
		Preload("User.Company").
		Where("uuid = ?", id).
		First(&verification).Error

	return verification, err
}

func (repo *EmailVerificationRepository) SetEmailVerificationToken(ctx context.Context, id uuid.UUID, tokenHash string) error {
	res := repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).
		Where("uuid = ?", id).
		Where("sent_at IS NULL").
		Where("used_at IS NULL").
		Update("token_hash", tokenHash)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (repo *EmailVerificationRepository) MarkEmailVerificationSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}

func (repo *EmailVerificationRepository) GetPendingEmailVerifications(
	ctx context.Context,
	now time.Time,
	createdBefore time.Time,
	queuedBefore time.Time,
	limit int,
) ([]models.EmailVerification, error) {
	verifications := []models.EmailVerification{}

	err := repo.DB.WithContext(ctx).
		Select("uuid", "queued_at").
		Where("sent_at IS NULL").
		Where("used_at IS NULL").
		Where("expires_at > ?", now).
		Where("created_at <= ?", createdBefore).
		Where("queued_at IS NULL OR queued_at <= ?", queuedBefore).
		Order("created_at").
		Limit(limit).
		Find(&verifications).Error

	return verifications, err
}

func (repo *EmailVerificationRepository) ClaimEmailVerification(ctx context.Context, verification models.EmailVerification, queuedAt time.Time) (bool, error) {
	res := repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).
		Where("uuid = ?", verification.UUID).
		Where(queuedAtIs(verification.QueuedAt)).
		Update("queued_at", queuedAt)

	return res.RowsAffected == 1, res.Error
}

func (repo *EmailVerificationRepository) ReleaseEmailVerification(ctx context.Context, verification models.EmailVerification, claimedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.EmailVerification{}).
		Where("uuid = ?", verification.UUID).
		Where("queued_at = ?", claimedAt).
		Update("queued_at", verification.QueuedAt).Error
}
