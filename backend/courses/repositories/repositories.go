package repositories

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

func userModuleIDs(db *gorm.DB, userId uuid.UUID) *gorm.DB {
	return db.Model(&models.Module{}).
		Select("modules.uuid").
		Joins("JOIN user_departments ON user_departments.department_uuid = modules.department_uuid AND user_departments.deleted_at IS NULL").
		Where("user_departments.user_uuid = ?", userId).
		Where("modules.status = ?", enums.ContentStatusPublished)
}

func userCaseIDs(db *gorm.DB, userId uuid.UUID, moduleId uuid.UUID) *gorm.DB {
	return db.Model(&models.Case{}).
		Select("cases.uuid").
		Where("cases.module_uuid = ?", moduleId).
		Where("cases.status = ?", enums.ContentStatusPublished).
		Where("cases.module_uuid IN (?)", userModuleIDs(db, userId))
}
