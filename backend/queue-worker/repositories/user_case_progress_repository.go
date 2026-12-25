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

type UserCaseProgressRepository struct {
	DB *gorm.DB
}

func NewUserCaseProgressRepository(db *gorm.DB) *UserCaseProgressRepository {
	return &UserCaseProgressRepository{
		DB: db,
	}
}

func (repo *UserCaseProgressRepository) ResetExpiredProgress(ctx context.Context, now time.Time, limit int) ([]uuid.UUID, error) {
	reset := []models.UserCaseProgress{}

	expired := repo.DB.Model(&models.UserCaseProgress{}).
		Select("user_case_progress.user_uuid, user_case_progress.case_uuid").
		Joins("JOIN cases ON cases.uuid = user_case_progress.case_uuid AND cases.deleted_at IS NULL").
		Joins("JOIN modules ON modules.uuid = cases.module_uuid AND modules.deleted_at IS NULL "+
			"AND modules.status = ? AND modules.certificate_enabled", enums.ContentStatusPublished).
		Joins("JOIN users ON users.uuid = user_case_progress.user_uuid AND users.deleted_at IS NULL "+
			"AND users.status <> ?", enums.UserStatusInactive).
		Joins("JOIN user_departments ON user_departments.user_uuid = users.uuid "+
			"AND user_departments.department_uuid = modules.department_uuid AND user_departments.deleted_at IS NULL").
		Joins("JOIN module_certificates ON module_certificates.user_uuid = users.uuid "+
			"AND module_certificates.module_uuid = modules.uuid AND module_certificates.deleted_at IS NULL "+
			"AND module_certificates.renewed_at IS NULL AND module_certificates.expires_at <= ?", now).
		Where("user_case_progress.status = ?", enums.CaseStatusCompleted).
		Where("COALESCE(user_case_progress.completed_at, user_case_progress.updated_at) <= module_certificates.expires_at").
		Limit(limit).
		Clauses(clause.Locking{Strength: "UPDATE", Table: clause.Table{Name: "user_case_progress"}, Options: "SKIP LOCKED"})

	err := repo.DB.WithContext(ctx).Model(&reset).
		Clauses(clause.Returning{Columns: []clause.Column{{Name: "user_uuid"}}}).
		Where("(user_uuid, case_uuid) IN (?)", expired).
		Updates(map[string]any{
			"status":                enums.CaseStatusNotStarted,
			"started_at":            nil,
			"deadline":              nil,
			"current_question_uuid": nil,
			"completed_at":          nil,
		}).Error

	userIds := make([]uuid.UUID, len(reset))
	for i, progress := range reset {
		userIds[i] = progress.UserUUID
	}
	return userIds, err
}
