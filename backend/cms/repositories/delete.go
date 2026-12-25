package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"reflect"
	"slices"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// Keeps the number of parameters in one statement below Postgres' limit.
const deleteBatchSize = 1000

type deletedRows struct {
	table *schema.Schema
	ids   []uuid.UUID
}

type foreignKey struct {
	model    any
	column   string
	onDelete string
}

func deleteWhere(db *gorm.DB, model any, query string, args ...any) error {
	return db.Where(query, args...).Transaction(func(tx *gorm.DB) error {
		count, err := deleteRows(tx, model)
		if err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}
		return nil
	})
}

func deleteOthers(tx *gorm.DB, model any, keep []uuid.UUID) error {
	if len(keep) > 0 {
		tx = tx.Where("uuid NOT IN ?", keep)
	}
	_, err := deleteRows(tx, model)
	return err
}

func deleteRows(matching *gorm.DB, model any) (int64, error) {
	db := newDB(matching)

	var deleted []deletedRows
	count, err := deleteCascading(matching, model, &deleted)
	if err != nil {
		return 0, err
	}

	for _, rows := range deleted {
		keys, err := foreignKeysTo(db, rows.table)
		if err != nil {
			return 0, err
		}
		for _, key := range keys {
			if key.onDelete != "SET NULL" {
				continue
			}
			err := db.Model(key.model).Where(key.column+" IN ?", rows.ids).Update(key.column, nil).Error
			if err != nil {
				return 0, err
			}
		}
	}

	return count, nil
}

func deleteCascading(matching *gorm.DB, model any, deleted *[]deletedRows) (int64, error) {
	db := newDB(matching)

	table, err := parseSchema(db, model)
	if err != nil {
		return 0, err
	}

	if table.LookUpField("uuid") == nil || table.LookUpField("deleted_at") == nil {
		res := matching.Delete(model)
		return res.RowsAffected, res.Error
	}

	ids := []uuid.UUID{}
	err = matching.Model(model).Clauses(clause.Locking{Strength: "UPDATE"}).Pluck("uuid", &ids).Error
	if err != nil || len(ids) == 0 {
		return 0, err
	}

	keys, err := foreignKeysTo(db, table)
	if err != nil {
		return 0, err
	}

	for batch := range slices.Chunk(ids, deleteBatchSize) {
		rows := db.Model(model).Where("uuid IN ?", batch)
		if hasContentStatus(table) {
			err = rows.Updates(map[string]any{"status": enums.ContentStatusArchived, "deleted_at": db.NowFunc()}).Error
		} else {
			err = rows.Delete(model).Error
		}
		if err != nil {
			return 0, err
		}
		*deleted = append(*deleted, deletedRows{table: table, ids: batch})

		for _, key := range keys {
			if key.onDelete != "CASCADE" {
				continue
			}
			if _, err := deleteCascading(db.Where(key.column+" IN ?", batch), key.model, deleted); err != nil {
				return 0, err
			}
		}
	}

	return int64(len(ids)), nil
}

func hasContentStatus(table *schema.Schema) bool {
	status := table.LookUpField("status")
	return status != nil && status.FieldType == reflect.TypeFor[enums.ContentStatus]()
}

func foreignKeysTo(db *gorm.DB, table *schema.Schema) ([]foreignKey, error) {
	keys := []foreignKey{}

	for _, model := range models.All() {
		child, err := parseSchema(db, model)
		if err != nil {
			return nil, err
		}
		for _, relation := range child.Relationships.BelongsTo {
			constraint := relation.ParseConstraint()
			if constraint == nil || relation.FieldSchema.Table != table.Table {
				continue
			}
			keys = append(keys, foreignKey{
				model:    model,
				column:   constraint.ForeignKeys[0].DBName,
				onDelete: constraint.OnDelete,
			})
		}
	}

	return keys, nil
}

func parseSchema(db *gorm.DB, model any) (*schema.Schema, error) {
	stmt := &gorm.Statement{DB: db}
	err := stmt.Parse(model)
	return stmt.Schema, err
}
