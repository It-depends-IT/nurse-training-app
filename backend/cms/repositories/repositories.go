package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func updateAll(db *gorm.DB, model any, omit ...string) error {
	omit = append(omit, "created_at", "deleted_at", clause.Associations)
	res := db.Model(model).Select("*").Omit(omit...).Updates(model)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func filterUUID(db *gorm.DB, column string, id uuid.UUID) *gorm.DB {
	if id == uuid.Nil {
		return db
	}
	return db.Where(column+" = ?", id)
}

func filterStatus(db *gorm.DB, status enums.ContentStatus) *gorm.DB {
	if status == "" {
		return db
	}
	if status == enums.ContentStatusArchived {
		db = db.Unscoped()
	}
	return db.Where("status = ?", status)
}

func updateContent(db *gorm.DB, model any, status enums.ContentStatus) error {
	if status == "" {
		return updateAll(db, model, "status")
	}
	return updateAll(db, model)
}

func questionInCase(db *gorm.DB, questionId, caseId uuid.UUID) (bool, error) {
	var count int64
	err := db.Model(&models.Question{}).
		Where("uuid = ?", questionId).
		Where("case_uuid = ?", caseId).
		Count(&count).Error

	return count > 0, err
}

func createLink(db *gorm.DB, model any) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Unscoped().Where("deleted_at IS NOT NULL").Delete(model).Error; err != nil {
			return err
		}
		return tx.Omit(clause.Associations).Create(model).Error
	})
}

func upsertAll[T any](db *gorm.DB, rows []T) error {
	if len(rows) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{
		DoUpdates: clause.AssignmentColumns([]string{"updated_at"}),
		UpdateAll: true,
	}).
		Omit(clause.Associations).
		CreateInBatches(&rows, 500).Error
}
