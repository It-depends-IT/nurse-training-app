package repositories

import (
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
