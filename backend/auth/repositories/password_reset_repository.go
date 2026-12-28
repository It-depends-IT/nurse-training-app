package repositories

import (
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PasswordResetRepository struct {
	DB *gorm.DB
}

func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{
		DB: db,
	}
}

func (repo *PasswordResetRepository) HasPasswordResetSince(ctx context.Context, userId uuid.UUID, since time.Time) (bool, error) {
	var count int64

	err := repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).
		Where("user_uuid = ?", userId).
		Where("created_at > ?", since).
		Count(&count).Error

	return count > 0, err
}

func (repo *PasswordResetRepository) CreatePasswordReset(ctx context.Context, reset *models.PasswordReset) error {
	return repo.DB.WithContext(ctx).Omit(clause.Associations).Create(reset).Error
}

func (repo *PasswordResetRepository) GetValidPasswordReset(ctx context.Context, tokenHash string, now time.Time) (models.PasswordReset, error) {
	var reset models.PasswordReset

	err := repo.DB.WithContext(ctx).
		Preload("User").
		Where("token_hash = ?", tokenHash).
		Where("used_at IS NULL").
		Where("expires_at > ?", now).
		First(&reset).Error

	return reset, err
}

func (repo *PasswordResetRepository) UsePasswordReset(ctx context.Context, reset models.PasswordReset, passwordHash string, usedAt time.Time) error {
	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.PasswordReset{}).
			Where("uuid = ?", reset.UUID).
			Where("used_at IS NULL").
			Update("used_at", usedAt)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		if err := tx.Model(&models.PasswordReset{}).
			Where("user_uuid = ?", reset.UserUUID).
			Where("used_at IS NULL").
			Update("used_at", usedAt).Error; err != nil {
			return err
		}

		if err := tx.Model(&models.Token{}).
			Where("user_uuid = ?", reset.UserUUID).
			Where("revoked_at IS NULL").
			Update("revoked_at", usedAt).Error; err != nil {
			return err
		}

		res = tx.Model(&models.User{}).
			Where("uuid = ?", reset.UserUUID).
			Updates(map[string]any{
				"password_hash":       passwordHash,
				"password_changed_at": usedAt,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}

		return nil
	})
}

func (repo *PasswordResetRepository) MarkPasswordResetQueued(ctx context.Context, id uuid.UUID, queuedAt time.Time) error {
	return repo.DB.WithContext(ctx).Model(&models.PasswordReset{}).Where("uuid = ?", id).Update("queued_at", queuedAt).Error
}
