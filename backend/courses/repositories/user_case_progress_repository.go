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

var inProgressStatuses = []enums.CaseStatus{enums.CaseStatusDoing, enums.CaseStatusExtended}

type UserCaseProgressRepository struct {
	DB *gorm.DB
}

func NewUserCaseProgressRepository(db *gorm.DB) *UserCaseProgressRepository {
	return &UserCaseProgressRepository{
		DB: db,
	}
}

func (repo *UserCaseProgressRepository) GetUserCaseProgress(userId uuid.UUID, caseId uuid.UUID) (models.UserCaseProgress, error) {
	var progress models.UserCaseProgress

	err := repo.DB.Where("user_uuid = ?", userId).Where("case_uuid = ?", caseId).First(&progress).Error

	return progress, err
}

func (repo *UserCaseProgressRepository) GetUserCaseProgresses(userId uuid.UUID, caseIds []uuid.UUID) ([]models.UserCaseProgress, error) {
	progresses := []models.UserCaseProgress{}

	if len(caseIds) == 0 {
		return progresses, nil
	}

	err := repo.DB.Where("user_uuid = ?", userId).Where("case_uuid IN ?", caseIds).Find(&progresses).Error

	return progresses, err
}

func (repo *UserCaseProgressRepository) StartUserCaseProgress(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, questionId uuid.UUID, startedAt time.Time) error {
	return repo.begin(ctx, userId, caseId, questionId, startedAt, clause.Where{Exprs: []clause.Expression{
		clause.Expr{SQL: "user_case_progress.status <> ?", Vars: []any{enums.CaseStatusCompleted}},
		clause.Expr{SQL: "user_case_progress.current_question_uuid IS NULL"},
	}})
}

func (repo *UserCaseProgressRepository) ResetUserCaseProgress(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, questionId uuid.UUID, startedAt time.Time) error {
	return repo.begin(ctx, userId, caseId, questionId, startedAt, clause.Where{})
}

func (repo *UserCaseProgressRepository) begin(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, questionId uuid.UUID, startedAt time.Time, onlyIf clause.Where) error {
	progress := models.UserCaseProgress{
		UserUUID:            userId,
		CaseUUID:            caseId,
		Status:              enums.CaseStatusDoing,
		StartedAt:           &startedAt,
		CurrentQuestionUUID: &questionId,
	}

	return repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("deleted_at IS NOT NULL").Delete(&progress).Error; err != nil {
			return err
		}

		return tx.Omit(clause.Associations).Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_uuid"}, {Name: "case_uuid"}},
			DoUpdates: clause.Set{
				{Column: clause.Column{Name: "status"}, Value: gorm.Expr(
					"CASE WHEN user_case_progress.status = ? THEN user_case_progress.status ELSE excluded.status END",
					enums.CaseStatusExtended,
				)},
				{Column: clause.Column{Name: "started_at"}, Value: gorm.Expr("COALESCE(user_case_progress.started_at, excluded.started_at)")},
				{Column: clause.Column{Name: "current_question_uuid"}, Value: gorm.Expr("excluded.current_question_uuid")},
				{Column: clause.Column{Name: "completed_at"}, Value: nil},
				{Column: clause.Column{Name: "updated_at"}, Value: gorm.Expr("excluded.updated_at")},
			},
			Where: onlyIf,
		}).Create(&progress).Error
	})
}

func (repo *UserCaseProgressRepository) MoveUserCaseProgress(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, fromQuestionId uuid.UUID, toQuestionId uuid.UUID) error {
	return repo.advance(ctx, userId, caseId, fromQuestionId, map[string]any{
		"current_question_uuid": toQuestionId,
	})
}

func (repo *UserCaseProgressRepository) CompleteUserCaseProgress(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, fromQuestionId uuid.UUID, completedAt time.Time) error {
	return repo.advance(ctx, userId, caseId, fromQuestionId, map[string]any{
		"status":                enums.CaseStatusCompleted,
		"completed_at":          completedAt,
		"current_question_uuid": nil,
	})
}

func (repo *UserCaseProgressRepository) FailUserCaseProgress(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, fromQuestionId uuid.UUID, completedAt time.Time) error {
	return repo.advance(ctx, userId, caseId, fromQuestionId, map[string]any{
		"status":                enums.CaseStatusFailed,
		"completed_at":          completedAt,
		"current_question_uuid": nil,
	})
}

func (repo *UserCaseProgressRepository) advance(ctx context.Context, userId uuid.UUID, caseId uuid.UUID, fromQuestionId uuid.UUID, updates map[string]any) error {
	res := repo.DB.WithContext(ctx).Model(&models.UserCaseProgress{}).
		Where("user_uuid = ?", userId).
		Where("case_uuid = ?", caseId).
		Where("current_question_uuid = ?", fromQuestionId).
		Where("status IN ?", inProgressStatuses).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
