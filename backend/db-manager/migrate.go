package main

import (
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"gorm.io/gorm"

	"backend/shared/models"
	"backend/shared/models/enums"
)

// Gorm does not drop tables automatically, so it has to be done manually
var obsoleteTables = []string{
	"revoked_tokens",
}

// Gorm does not change or drop existing indexes either. These are replaced by
// indexes that ignore soft-deleted rows or renewed certificates, so their values can
// be used again.
var obsoleteIndexes = []struct {
	model any
	name  string
}{
	{&models.User{}, "idx_users_email"},
	{&models.CompanyBranding{}, "idx_company_brandings_company_uuid"},
	{&models.ModuleCertificate{}, "idx_module_certificates_user_module"},
}

// migrate runs the migration in nine phases:
//  1. create the enum types (and add any new enum values).
//  2. rename columns, so they keep their data.
//  3. add columns that existing rows need a value for, together with that value.
//  4. create/alter the tables without foreign keys.
//  5. archive content that was soft-deleted before it had a status.
//  6. add missing foreign key constraints.
//  7. drop tables and indexes that are no longer used.
//  8. install the triggers that write and protect the audit logs.
//  9. create the built-in roles.
//
// Splitting tables and constraints allows circular references between tables.
func migrate(db *gorm.DB, enumTypes []enums.Enum, values []any, logger *slog.Logger) error {
	if err := migrateEnums(db, enumTypes, logger); err != nil {
		return fmt.Errorf("enums: %w", err)
	}

	if err := renameCreatedColumns(db, logger); err != nil {
		return fmt.Errorf("created_at: %w", err)
	}

	if err := addUpdatedAt(db, logger); err != nil {
		return fmt.Errorf("updated_at: %w", err)
	}

	if err := addEmailVerifiedAt(db, logger); err != nil {
		return fmt.Errorf("email_verified_at: %w", err)
	}

	if err := addContentStatus(db, logger); err != nil {
		return fmt.Errorf("content status: %w", err)
	}

	if err := migrateTables(db, values); err != nil {
		return fmt.Errorf("tables: %w", err)
	}

	if err := archiveDeletedContent(db, logger); err != nil {
		return fmt.Errorf("archive deleted content: %w", err)
	}

	if err := migrateConstraints(db, values, logger); err != nil {
		return fmt.Errorf("constraints: %w", err)
	}

	if err := dropObsoleteTables(db, logger); err != nil {
		return fmt.Errorf("obsolete tables: %w", err)
	}

	if err := dropObsoleteIndexes(db, logger); err != nil {
		return fmt.Errorf("obsolete indexes: %w", err)
	}

	if err := migrateAudit(db, values); err != nil {
		return fmt.Errorf("audit logs: %w", err)
	}

	if err := migrateSystemRoles(db, logger); err != nil {
		return fmt.Errorf("system roles: %w", err)
	}

	return nil
}

func migrateEnums(db *gorm.DB, enumTypes []enums.Enum, logger *slog.Logger) error {
	for _, enum := range enumTypes {
		var exists bool
		if err := db.Raw(
			"SELECT EXISTS (SELECT 1 FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE t.typname = ? AND n.nspname = current_schema())",
			enum.Name,
		).Scan(&exists).Error; err != nil {
			return fmt.Errorf("check %s: %w", enum.Name, err)
		}

		if !exists {
			literals := make([]string, len(enum.Values))
			for i, value := range enum.Values {
				literals[i] = quoteLiteral(value)
			}

			sql := fmt.Sprintf("CREATE TYPE %s AS ENUM (%s)", db.Statement.Quote(enum.Name), strings.Join(literals, ", "))
			if err := db.Exec(sql).Error; err != nil {
				return fmt.Errorf("create %s: %w", enum.Name, err)
			}
			logger.Info("created enum", "enum", enum.Name)
			continue
		}

		for _, value := range enum.Values {
			sql := fmt.Sprintf("ALTER TYPE %s ADD VALUE IF NOT EXISTS %s", db.Statement.Quote(enum.Name), quoteLiteral(value))
			if err := db.Exec(sql).Error; err != nil {
				return fmt.Errorf("add value %s to %s: %w", value, enum.Name, err)
			}
		}
	}

	return nil
}

func quoteLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func migrateTables(db *gorm.DB, values []any) error {
	previous := db.Config.DisableForeignKeyConstraintWhenMigrating
	db.Config.DisableForeignKeyConstraintWhenMigrating = true
	defer func() { db.Config.DisableForeignKeyConstraintWhenMigrating = previous }()

	return db.AutoMigrate(values...)
}

func archiveDeletedContent(db *gorm.DB, logger *slog.Logger) error {
	for _, model := range []any{&models.Module{}, &models.Case{}, &models.Theory{}} {
		res := db.Unscoped().Model(model).
			Where("deleted_at IS NOT NULL").
			Where("status <> ?", enums.ContentStatusArchived).
			UpdateColumn("status", enums.ContentStatusArchived)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			logger.Info("archived deleted content", "model", fmt.Sprintf("%T", model), "count", res.RowsAffected)
		}
	}

	return nil
}

func migrateConstraints(db *gorm.DB, values []any, logger *slog.Logger) error {
	migrator := db.Migrator()

	for _, value := range values {
		stmt := &gorm.Statement{DB: db}
		if err := stmt.Parse(value); err != nil {
			return fmt.Errorf("parse %T: %w", value, err)
		}

		// The table a constraint is created on, by constraint name.
		tables := map[string]string{}
		for _, rel := range stmt.Schema.Relationships.Relations {
			if rel.Field.IgnoreMigration {
				continue
			}
			// Has-many relations (Role.Permissions) declare a constraint on the
			// other table; gorm creates it on that table.
			if c := rel.ParseConstraint(); c != nil {
				tables[c.Name] = c.Schema.Table
			}
		}

		names := make([]string, 0, len(tables))
		for name := range tables {
			names = append(names, name)
		}
		sort.Strings(names)

		for _, name := range names {
			if migrator.HasConstraint(value, name) {
				continue
			}
			if err := migrator.CreateConstraint(value, name); err != nil {
				return fmt.Errorf("create %s on %s: %w", name, tables[name], err)
			}
			logger.Info("created constraint", "table", tables[name], "constraint", name)
		}
	}

	return nil
}

func dropObsoleteTables(db *gorm.DB, logger *slog.Logger) error {
	migrator := db.Migrator()

	for _, table := range obsoleteTables {
		if !migrator.HasTable(table) {
			continue
		}
		if err := migrator.DropTable(table); err != nil {
			return fmt.Errorf("drop %s: %w", table, err)
		}
		logger.Info("dropped obsolete table", "table", table)
	}

	return nil
}

func dropObsoleteIndexes(db *gorm.DB, logger *slog.Logger) error {
	migrator := db.Migrator()

	for _, index := range obsoleteIndexes {
		if !migrator.HasIndex(index.model, index.name) {
			continue
		}
		if err := migrator.DropIndex(index.model, index.name); err != nil {
			return fmt.Errorf("drop %s: %w", index.name, err)
		}
		logger.Info("dropped obsolete index", "index", index.name)
	}

	return nil
}

// renameCreatedColumns renames created to created_at on the tables that had it
// before every model got a created_at. Gorm would add a new, empty column.
func renameCreatedColumns(db *gorm.DB, logger *slog.Logger) error {
	migrator := db.Migrator()

	for _, model := range []any{
		&models.User{},
		&models.Token{},
		&models.PasswordReset{},
		&models.EmailVerification{},
		&models.Passkey{},
		&models.Asset{},
	} {
		if !migrator.HasTable(model) || !migrator.HasColumn(model, "created") {
			continue
		}
		if err := migrator.RenameColumn(model, "created", "created_at"); err != nil {
			return fmt.Errorf("rename on %T: %w", model, err)
		}
		logger.Info("renamed created to created_at", "model", fmt.Sprintf("%T", model))
	}

	return nil
}

// addUpdatedAt adds updated_at and sets it to created_at for existing rows, so
// they don't all look like they were changed during the migration. It runs before
// the other data migrations, which use UpdateColumn to leave it alone.
func addUpdatedAt(db *gorm.DB, logger *slog.Logger) error {
	return db.Transaction(func(tx *gorm.DB) error {
		migrator := tx.Migrator()
		for _, model := range models.All() {
			stmt := &gorm.Statement{DB: tx}
			if err := stmt.Parse(model); err != nil {
				return err
			}
			if stmt.Schema.LookUpField("UpdatedAt") == nil || !migrator.HasTable(model) || migrator.HasColumn(model, "UpdatedAt") {
				continue
			}

			for _, field := range []string{"CreatedAt", "UpdatedAt"} {
				if migrator.HasColumn(model, field) {
					continue
				}
				if err := migrator.AddColumn(model, field); err != nil {
					return err
				}
			}

			// Unscoped because deleted_at may not exist yet.
			res := tx.Unscoped().Model(model).Where("TRUE").UpdateColumn("updated_at", gorm.Expr("created_at"))
			if res.Error != nil {
				return res.Error
			}
			logger.Info("added updated_at", "table", stmt.Schema.Table, "count", res.RowsAffected)
		}
		return nil
	})
}

// addEmailVerifiedAt adds users.email_verified_at and marks the users that
// existed before email verification was added as verified, so they can still
// log in. Both happen in one transaction: once the column exists, the existing
// users can no longer be told apart from new, unverified ones.
func addEmailVerifiedAt(db *gorm.DB, logger *slog.Logger) error {
	return db.Transaction(func(tx *gorm.DB) error {
		migrator := tx.Migrator()
		if !migrator.HasTable(&models.User{}) || migrator.HasColumn(&models.User{}, "EmailVerifiedAt") {
			return nil
		}

		if err := migrator.AddColumn(&models.User{}, "EmailVerifiedAt"); err != nil {
			return err
		}

		// Unscoped because users.deleted_at may not exist yet.
		res := tx.Unscoped().Model(&models.User{}).
			Where("email_verified_at IS NULL").
			UpdateColumn("email_verified_at", gorm.Expr("created_at"))
		if res.Error != nil {
			return res.Error
		}

		logger.Info("marked existing users as verified", "count", res.RowsAffected)
		return nil
	})
}

// addContentStatus adds the status and publishes the content that existed before
// it, so trainees can still see it. New content defaults to CONCEPT.
func addContentStatus(db *gorm.DB, logger *slog.Logger) error {
	return db.Transaction(func(tx *gorm.DB) error {
		migrator := tx.Migrator()
		for _, model := range []any{&models.Module{}, &models.Case{}, &models.Theory{}} {
			if !migrator.HasTable(model) || migrator.HasColumn(model, "Status") {
				continue
			}
			if err := migrator.AddColumn(model, "Status"); err != nil {
				return err
			}

			// Unscoped because deleted_at may not exist yet.
			res := tx.Unscoped().Model(model).Where("TRUE").UpdateColumn("status", enums.ContentStatusPublished)
			if res.Error != nil {
				return res.Error
			}
			logger.Info("published existing content", "model", fmt.Sprintf("%T", model), "count", res.RowsAffected)
		}
		return nil
	})
}

// migrateSystemRoles makes sure the built-in roles exist. They have no company
// and no permissions; their type alone decides what they can do.
func migrateSystemRoles(db *gorm.DB, logger *slog.Logger) error {
	roles := []models.Role{
		{
			Name:        "General admin",
			Description: ptr("Full access to every company"),
			Type:        enums.RoleTypeGeneralAdmin,
		},
		{
			Name:        "Company admin",
			Description: ptr("Full access to the user's own company"),
			Type:        enums.RoleTypeCompanyAdmin,
		},
	}

	for _, role := range roles {
		res := db.Where("type = ?", role.Type).Where("company_uuid IS NULL").FirstOrCreate(&role)
		if res.Error != nil {
			return fmt.Errorf("create %s: %w", role.Type, res.Error)
		}
		if res.RowsAffected > 0 {
			logger.Info("created system role", "role", role.Type)
		}
	}

	return nil
}
