package repositories

import (
	"backend/shared/models"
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

func (repo *PasswordResetRepository) GetPasswordReset(id uuid.UUID) (models.PasswordReset, error) {
	var reset models.PasswordReset

	err := repo.DB.Preload("User").
		Where("uuid = ?", id).
		First(&reset).Error

	return reset, err
}

func (repo *PasswordResetRepository) SetPasswordResetToken(id uuid.UUID, tokenHash string) error {
	res := repo.DB.Model(&models.PasswordReset{}).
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

func (repo *PasswordResetRepository) MarkPasswordResetSent(id uuid.UUID, sentAt time.Time) error {
	return repo.DB.Model(&models.PasswordReset{}).Where("uuid = ?", id).Update("sent_at", sentAt).Error
}
