package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

	"github.com/google/uuid"
)

type CourseReminderSettingService struct {
	Repo *repositories.CourseReminderSettingRepository
}

func NewCourseReminderSettingService(repo *repositories.CourseReminderSettingRepository) *CourseReminderSettingService {
	return &CourseReminderSettingService{
		Repo: repo,
	}
}

func (s *CourseReminderSettingService) GetCourseReminderSettings(permissions rbac.Permissions) ([]models.CourseReminderSetting, error) {
	return s.Repo.GetCourseReminderSettings(permissions)
}

func (s *CourseReminderSettingService) GetCourseReminderSetting(permissions rbac.Permissions, id uuid.UUID) (models.CourseReminderSetting, error) {
	return s.Repo.GetCourseReminderSetting(permissions, id)
}

func (s *CourseReminderSettingService) CreateCourseReminderSetting(permissions rbac.Permissions, setting *models.CourseReminderSetting) (models.CourseReminderSetting, error) {
	if err := s.Repo.CheckReferences(permissions, setting); err != nil {
		return models.CourseReminderSetting{}, err
	}
	if err := s.Repo.CreateCourseReminderSetting(setting); err != nil {
		return models.CourseReminderSetting{}, err
	}

	return s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
}

func (s *CourseReminderSettingService) UpdateCourseReminderSetting(permissions rbac.Permissions, setting *models.CourseReminderSetting) (models.CourseReminderSetting, error) {
	existing, err := s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
	if err != nil {
		return models.CourseReminderSetting{}, err
	}
	if existing.CompanyUUID != setting.CompanyUUID {
		return models.CourseReminderSetting{}, ErrReminderSettingCompanyChange
	}
	if err := s.Repo.UpdateCourseReminderSetting(permissions, setting); err != nil {
		return models.CourseReminderSetting{}, err
	}

	return s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
}

func (s *CourseReminderSettingService) DeleteCourseReminderSetting(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCourseReminderSetting(permissions, id)
}
