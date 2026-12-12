package repositories

import (
	"backend/shared/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// updateAll overwrites every column of the existing row identified by the
// model's primary key, except the omitted ones. Associations are not touched.
// It returns gorm.ErrRecordNotFound when no row matches, instead of inserting
// one like gorm's Save would.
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

// deleteWhere deletes the matching rows, returning gorm.ErrRecordNotFound when
// there were none.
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

// filterUUID limits the query to rows with the given value. A filter the client
// left out is uuid.Nil and matches everything.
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

// upsertAll inserts the rows, replacing every column of the ones that exist.
func upsertAll[T any](db *gorm.DB, rows []T) error {
	if len(rows) == 0 {
		return nil
	}
	return db.Clauses(clause.OnConflict{UpdateAll: true}).
		Omit(clause.Associations).
		CreateInBatches(&rows, 500).Error
}

// deleteOthers deletes the rows of the query that aren't in keep.
func deleteOthers(db *gorm.DB, model any, keep []uuid.UUID) error {
	if len(keep) > 0 {
		db = db.Where("uuid NOT IN ?", keep)
	}
	return db.Delete(model).Error
}
