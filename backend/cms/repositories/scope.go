package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type companyRows func(db *gorm.DB, permissions rbac.Permissions) *gorm.DB

func companyUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	companies := db.Model(&models.Company{}).Select("uuid")
	if permissions.GeneralAdmin {
		return companies
	}
	return companies.Where("uuid = ?", permissions.CompanyUUID)
}

func userUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.User{}).Select("uuid"), permissions, "company_uuid", companyUUIDs)
}

func departmentUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.CompanyDepartment{}).Select("uuid"), permissions, "company_uuid", companyUUIDs)
}

func moduleUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.Module{}).Select("uuid"), permissions, "department_uuid", departmentUUIDs)
}

func caseUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.Case{}).Select("uuid"), permissions, "module_uuid", moduleUUIDs)
}

func questionUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.Question{}).Select("uuid"), permissions, "case_uuid", caseUUIDs)
}

func assetUUIDs(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	return inCompany(db.Model(&models.Asset{}).Select("uuid"), permissions, "company_uuid", companyUUIDs)
}

func inCompany(db *gorm.DB, permissions rbac.Permissions, column string, rows companyRows) *gorm.DB {
	if permissions.GeneralAdmin {
		return db
	}

	scope := newDB(db)
	if db.Statement.Unscoped {
		scope = scope.Unscoped()
	}
	return db.Where(column+" IN (?)", rows(scope, permissions))
}

type relation struct {
	name     string
	rows     companyRows
	resource enums.PermissionResource
}

func related(name string, rows companyRows, resource enums.PermissionResource) relation {
	return relation{name: name, rows: rows, resource: resource}
}

func withRelations(db *gorm.DB, permissions rbac.Permissions, relations ...relation) *gorm.DB {
	for _, relation := range relations {
		if relation.resource != "" && !permissions.Can(permissions.CompanyUUID, relation.resource, enums.PermissionAccessRead) {
			continue
		}
		db = db.Preload(relation.name, func(tx *gorm.DB) *gorm.DB {
			return inCompany(tx, permissions, "uuid", relation.rows)
		})
	}
	return db
}

type reference struct {
	rows companyRows
	id   *uuid.UUID
}

func ref(rows companyRows, id *uuid.UUID) reference {
	return reference{rows: rows, id: id}
}

func checkInCompany(db *gorm.DB, permissions rbac.Permissions, refs ...reference) error {
	conditions := []string{}
	args := []any{}
	for _, ref := range refs {
		if ref.id == nil {
			continue
		}
		conditions = append(conditions, "? IN (?)")
		args = append(args, *ref.id, ref.rows(newDB(db), permissions))
	}
	if len(conditions) == 0 {
		return nil
	}

	var valid bool
	if err := newDB(db).Raw("SELECT "+strings.Join(conditions, " AND "), args...).Scan(&valid).Error; err != nil {
		return err
	}
	if !valid {
		return gorm.ErrForeignKeyViolated
	}
	return nil
}

func withoutProtectedUsers(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	if permissions.GeneralAdmin {
		return db
	}

	protected := []enums.RoleType{enums.RoleTypeGeneralAdmin}
	if !permissions.IsCompanyAdminOf(permissions.CompanyUUID) {
		protected = append(protected, enums.RoleTypeCompanyAdmin)
	}

	admins := newDB(db).Model(&models.UserRole{}).
		Select("user_roles.user_uuid").
		Joins("JOIN roles ON roles.uuid = user_roles.role_uuid").
		Where("roles.type IN ?", protected)

	return db.Where("uuid NOT IN (?)", admins)
}

func newDB(db *gorm.DB) *gorm.DB {
	return db.Session(&gorm.Session{NewDB: true})
}
