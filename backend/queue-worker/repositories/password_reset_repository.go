package repositories

import (
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PasswordResetRepository struct {
	DB *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{
		DB: db,
	}
}

func (repo *PasswordResetRepository) GetPasswordReset(ctx context.Context, id uuid.UUID) (models.PasswordReset, error) {
	var reset models.PasswordReset

	err := repo.DB.WithContext(ctx).
		Preload("User.Company").
		Where("uuid = ?", id).
		First(&reset).Error

	return reset, err
}

func (repo *PasswordResetRepository) SetPasswordResetToken(ctx context.Context, id uuid.UUID, tokenHash string) error {
	res := repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).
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

func (repo *PasswordResetRepository) MarkPasswordResetSent(ctx context.Context, id uuid.UUID, sentAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}

func (repo *PasswordResetRepository) GetPendingPasswordResets(
	ctx context.Context,
	now time.Time,
	createdBefore time.Time,
	queuedBefore time.Time,
	limit int,
) ([]models.PasswordReset, error) {
	resets := []models.PasswordReset{}

	err := repo.DB.WithContext(ctx).
		Select("uuid", "queued_at").
		Where("sent_at IS NULL").
		Where("used_at IS NULL").
		Where("expires_at > ?", now).
		Where("created_at <= ?", createdBefore).
		Where("queued_at IS NULL OR queued_at <= ?", queuedBefore).
		Order("created_at").
		Limit(limit).
		Find(&resets).Error

	return resets, err
}

func (repo *PasswordResetRepository) ClaimPasswordReset(ctx context.Context, reset models.PasswordReset, queuedAt time.Time) (bool, error) {
	res := repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).
		Where("uuid = ?", reset.UUID).
		Where(queuedAtIs(reset.QueuedAt)).
		Update("queued_at", queuedAt)

	return res.RowsAffected == 1, res.Error
}

func (repo *PasswordResetRepository) ReleasePasswordReset(ctx context.Context, reset models.PasswordReset, claimedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).
		Where("uuid = ?", reset.UUID).
		Where("queued_at = ?", claimedAt).
		Update("queued_at", reset.QueuedAt).Error
}
