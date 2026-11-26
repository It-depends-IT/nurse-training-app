package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"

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

// checkInCompany makes sure a written row only references rows of the user's
// company. A reference to another company is reported as a foreign key
// violation, so it doesn't reveal that the row exists.
func checkInCompany(db *gorm.DB, permissions rbac.Permissions, rows companyRows, id *uuid.UUID) error {
	if permissions.GeneralAdmin || id == nil {
		return nil
	}

	var count int64
	if err := rows(newDB(db), permissions.CompanyUUID).Where("uuid = ?", *id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrForeignKeyViolated
	}
	return nil
}

// withoutGeneralAdmins keeps users who aren't general admins from changing or
// deleting general admins that belong to their company.
func withoutGeneralAdmins(db *gorm.DB, permissions rbac.Permissions) *gorm.DB {
	if permissions.GeneralAdmin {
		return db
	}

	generalAdmins := newDB(db).Model(&models.UserRole{}).
		Select("user_roles.user_uuid").
		Joins("JOIN roles ON roles.uuid = user_roles.role_uuid").
		Where("roles.type = ?", enums.RoleTypeGeneralAdmin)

	return db.Where("uuid NOT IN (?)", generalAdmins)
}

// newDB returns db without the conditions of the query it is part of, to
// build subqueries from.
func newDB(db *gorm.DB) *gorm.DB {
	return db.Session(&gorm.Session{NewDB: true})
}
