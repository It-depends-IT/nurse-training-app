package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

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

func (s *CourseReminderSettingService) CreateCourseReminderSetting(ctx context.Context, permissions rbac.Permissions, setting *models.CourseReminderSetting) (models.CourseReminderSetting, error) {
	if err := s.Repo.CheckReferences(permissions, setting); err != nil {
		return models.CourseReminderSetting{}, err
	}
	if err := s.Repo.CreateCourseReminderSetting(ctx, setting); err != nil {
		return models.CourseReminderSetting{}, err
	}

	return s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
}

func (s *CourseReminderSettingService) UpdateCourseReminderSetting(ctx context.Context, permissions rbac.Permissions, setting *models.CourseReminderSetting) (models.CourseReminderSetting, error) {
	existing, err := s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
	if err != nil {
		return models.CourseReminderSetting{}, err
	}
	if existing.CompanyUUID != setting.CompanyUUID {
		return models.CourseReminderSetting{}, ErrReminderSettingCompanyChange
	}
	if err := s.Repo.UpdateCourseReminderSetting(ctx, permissions, setting); err != nil {
		return models.CourseReminderSetting{}, err
	}

	return s.Repo.GetCourseReminderSetting(permissions, setting.UUID)
}

func (s *CourseReminderSettingService) DeleteCourseReminderSetting(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCourseReminderSetting(ctx, permissions, id)
}
