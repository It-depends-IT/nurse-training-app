package repositories

import (
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PasskeyRepository struct {
	DB *gorm.DB
}

func NewPasskeyRepository(db *gorm.DB) *PasskeyRepository {
	return &PasskeyRepository{
		DB: db,
	}
}

func (repo *PasskeyRepository) GetPasskeys(userId uuid.UUID) ([]models.Passkey, error) {
	var passkeys []models.Passkey

	err := repo.DB.Where("user_uuid = ?", userId).Order("created_at").Find(&passkeys).Error

	return passkeys, err
}

func (repo *PasskeyRepository) CountPasskeys(userId uuid.UUID) (int64, error) {
	var count int64

	err := repo.DB.Model(&models.Passkey{}).Where("user_uuid = ?", userId).Count(&count).Error

	return count, err
}

func (repo *PasskeyRepository) CreatePasskey(ctx context.Context, passkey *models.Passkey) error {
	return repo.DB.WithContext(ctx).Create(passkey).Error
}

func (repo *PasskeyRepository) UpdatePasskeyCredential(ctx context.Context, userId uuid.UUID, credentialId []byte, credential []byte) error {
	res := repo.DB.WithContext(ctx).Model(&models.Passkey{}).
		Where("user_uuid = ?", userId).
		Where("credential_id = ?", credentialId).
		Updates(map[string]any{
			"credential": credential,
			"last_used":  gorm.Expr("now()"),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (repo *PasskeyRepository) DeletePasskey(ctx context.Context, userId uuid.UUID, id uuid.UUID) error {
	res := repo.DB.WithContext(ctx).Where("user_uuid = ?", userId).Where("uuid = ?", id).Delete(&models.Passkey{})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
