package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type companyRows func(db *gorm.DB, companyId uuid.UUID) *gorm.DB

func companyUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.Company{}).Select("uuid").Where("uuid = ?", companyId)
}

func userUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.User{}).Select("uuid").Where("company_uuid = ?", companyId)
}

func departmentUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.CompanyDepartment{}).Select("uuid").Where("company_uuid = ?", companyId)
}

func moduleUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.Module{}).Select("uuid").Where("department_uuid IN (?)", departmentUUIDs(db, companyId))
}

func caseUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.Case{}).Select("uuid").Where("module_uuid IN (?)", moduleUUIDs(db, companyId))
}

func questionUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.Question{}).Select("uuid").Where("case_uuid IN (?)", caseUUIDs(db, companyId))
}

func assetUUIDs(db *gorm.DB, companyId uuid.UUID) *gorm.DB {
	return db.Model(&models.Asset{}).Select("uuid").Where("company_uuid = ?", companyId)
}

func inCompany(db *gorm.DB, permissions rbac.Permissions, column string, rows companyRows) *gorm.DB {
	if permissions.GeneralAdmin {
		return db
	}
	return db.Where(column+" IN (?)", rows(newDB(db), permissions.CompanyUUID))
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
	if permissions.GeneralAdmin {
		return nil
	}

	conditions := []string{}
	args := []any{}
	for _, ref := range refs {
		if ref.id == nil {
			continue
		}
		conditions = append(conditions, "? IN (?)")
		args = append(args, *ref.id, ref.rows(newDB(db), permissions.CompanyUUID))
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
