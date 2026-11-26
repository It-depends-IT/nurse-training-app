package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// companyRows selects the UUIDs of the rows of a table that belong to the
// company. Every CMS resource belongs to a company, directly or through its
// parents.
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

// inCompany limits a query to the rows whose column references a row of the
// user's company. General admins see every company.
func inCompany(db *gorm.DB, permissions rbac.Permissions, column string, rows companyRows) *gorm.DB {
	if permissions.GeneralAdmin {
		return db
	}
	return db.Where(column+" IN (?)", rows(newDB(db), permissions.CompanyUUID))
}

// reference is a UUID that a written row references, with the rows of the
// company it has to be one of. A nil UUID references nothing.
type reference struct {
	rows companyRows
	id   *uuid.UUID
}

func ref(rows companyRows, id *uuid.UUID) reference {
	return reference{rows: rows, id: id}
}

// checkInCompany makes sure a written row only references rows of the user's
// company, in a single query. A reference to another company is reported as a
// foreign key violation, so it doesn't reveal that the row exists.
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

// withoutProtectedUsers keeps users from changing or deleting admins they
// couldn't assign the role of: general admins can only be changed by general
// admins, and company admins only by company admins.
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

// newDB returns db without the conditions of the query it is part of, to
// build subqueries from.
func newDB(db *gorm.DB) *gorm.DB {
	return db.Session(&gorm.Session{NewDB: true})
}
