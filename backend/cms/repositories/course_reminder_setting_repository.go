package repositories

import (
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CourseReminderSettingRepository struct {
	DB *gorm.DB
}

func NewCourseReminderSettingRepository(db *gorm.DB) *CourseReminderSettingRepository {
	return &CourseReminderSettingRepository{
		DB: db,
	}
}

func (repo *CourseReminderSettingRepository) scoped(permissions rbac.Permissions) *gorm.DB {
	return inCompany(repo.DB, permissions, "company_uuid", companyUUIDs)
}

func (repo *CourseReminderSettingRepository) CheckReferences(permissions rbac.Permissions, setting *models.CourseReminderSetting) error {
	return checkInCompany(repo.DB, permissions, ref(companyUUIDs, &setting.CompanyUUID))
}

func (repo *CourseReminderSettingRepository) GetCourseReminderSettings(permissions rbac.Permissions) ([]models.CourseReminderSetting, error) {
	settings := []models.CourseReminderSetting{}

	err := repo.scoped(permissions).Find(&settings).Error

	return settings, err
}

func (repo *CourseReminderSettingRepository) GetCourseReminderSetting(permissions rbac.Permissions, id uuid.UUID) (models.CourseReminderSetting, error) {
	var setting models.CourseReminderSetting

	err := repo.scoped(permissions).First(&setting, "uuid = ?", id).Error

	return setting, err
}

func (repo *CourseReminderSettingRepository) CreateCourseReminderSetting(ctx context.Context, setting *models.CourseReminderSetting) error {
	return repo.DB.WithContext(ctx).Create(setting).Error
}

func (repo *CourseReminderSettingRepository) UpdateCourseReminderSetting(ctx context.Context, permissions rbac.Permissions, setting *models.CourseReminderSetting) error {
	return updateAll(repo.scoped(permissions).WithContext(ctx), setting)
}

func (repo *CourseReminderSettingRepository) DeleteCourseReminderSetting(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return deleteWhere(repo.scoped(permissions).WithContext(ctx), &models.CourseReminderSetting{}, "uuid = ?", id)
}
