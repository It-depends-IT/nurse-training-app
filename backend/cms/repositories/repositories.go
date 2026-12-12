package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func updateAll(db *gorm.DB, model any, omit ...string) error {
	res := db.Model(model).Select("*").Omit(append(omit, clause.Associations)...).Updates(model)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func deleteWhere(db *gorm.DB, model any, query string, args ...any) error {
	res := db.Where(query, args...).Delete(model)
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

func questionInCase(db *gorm.DB, questionId, caseId uuid.UUID) (bool, error) {
	var count int64
	err := db.Model(&models.Question{}).
		Where("uuid = ?", questionId).
		Where("case_uuid = ?", caseId).
		Count(&count).Error

	return count > 0, err
}

func upsertAll[T any](db *gorm.DB, rows []T) error {
	if len(rows) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{UpdateAll: true}).
		Omit(clause.Associations).
		CreateInBatches(&rows, 500).Error
}

func deleteOthers(db *gorm.DB, model any, keep []uuid.UUID) error {
	if len(keep) > 0 {
		db = db.Where("uuid NOT IN ?", keep)
	}
	return db.Delete(model).Error
}
