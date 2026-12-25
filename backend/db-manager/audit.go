package main

import (
	_ "embed"
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"backend/shared/models"
)

//go:embed audit.sql
var auditSQL string

var unauditedTables = map[string]bool{
	models.AuditLog{}.TableName():       true,
	models.CourseReminder{}.TableName(): true,
}

var (
	unauditedColumns = []string{"created_at", "updated_at", "queued_at"}

	unauditedTableColumns = map[string][]string{
		models.Passkey{}.TableName():           {"credential", "last_used"},
		models.PasswordReset{}.TableName():     {"token_hash"},
		models.EmailVerification{}.TableName(): {"token_hash"},
		models.UserCaseProgress{}.TableName():  {"current_question_uuid"},
	}
)

func migrateAudit(db *gorm.DB, values []any) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(auditSQL).Error; err != nil {
			return err
		}

		for _, value := range values {
			stmt := &gorm.Statement{DB: tx}
			if err := stmt.Parse(value); err != nil {
				return fmt.Errorf("parse %T: %w", value, err)
			}
			table := stmt.Schema.Table

			if unauditedTables[table] {
				if err := tx.Exec("DROP TRIGGER IF EXISTS audit_row_change ON " + stmt.Quote(table)).Error; err != nil {
					return fmt.Errorf("drop trigger on %s: %w", table, err)
				}
				continue
			}

			ignored := append(append([]string{}, unauditedColumns...), unauditedTableColumns[table]...)
			sql := fmt.Sprintf("CREATE OR REPLACE TRIGGER audit_row_change AFTER INSERT OR UPDATE OR DELETE ON %s "+
				"FOR EACH ROW EXECUTE FUNCTION audit_row_change(%s, %s, %s)",
				stmt.Quote(table),
				quoteArray(stmt.Schema.PrimaryFieldDBNames),
				quoteArray(ignored),
				quoteArray(secretColumns(stmt.Schema)),
			)
			if err := tx.Exec(sql).Error; err != nil {
				return fmt.Errorf("create trigger on %s: %w", table, err)
			}
		}
		return nil
	})
}

func secretColumns(table *schema.Schema) []string {
	columns := []string{}
	for _, field := range table.Fields {
		if field.DBName != "" && field.Tag.Get("json") == "-" && field.TagSettings["TYPE"] != "timestamp" {
			columns = append(columns, field.DBName)
		}
	}
	return columns
}

func quoteArray(columns []string) string {
	return quoteLiteral("{" + strings.Join(columns, ",") + "}")
}
