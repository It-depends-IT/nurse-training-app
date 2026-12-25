package repositories

import (
	"backend/shared/models"
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SessionRepository struct {
	DB *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{
		DB: db,
	}
}

func (repo *SessionRepository) GetSessions(userId uuid.UUID, now time.Time) ([]models.Token, error) {
	sessions := []models.Token{}

	err := repo.DB.Where("user_uuid = ?", userId).
		Where("revoked_at IS NULL").
		Where("expires_at > ?", now).
		Order("created_at DESC").
		Find(&sessions).Error

	return sessions, err
}

func (repo *SessionRepository) RevokeSession(ctx context.Context, userId uuid.UUID, id uuid.UUID, now time.Time) error {
	res := repo.DB.WithContext(ctx).Model(&models.Token{}).
		Where("user_uuid = ?", userId).
		Where("uuid = ?", id).
		Where("revoked_at IS NULL").
		Where("expires_at > ?", now).
		Update("revoked_at", now)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
