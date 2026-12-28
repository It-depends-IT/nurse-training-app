package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CourseReminderSettingController struct {
	Service *services.CourseReminderSettingService
}

func NewCourseReminderSettingController(service *services.CourseReminderSettingService) *CourseReminderSettingController {
	return &CourseReminderSettingController{
		Service: service,
	}
}

func (ctrl *CourseReminderSettingController) GetCourseReminderSettings(ctx context.Context, _ *struct{}) (*Output[[]models.CourseReminderSetting], error) {
	settings, err := ctrl.Service.GetCourseReminderSettings(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "course reminder setting")
	}

	return output(settings), nil
}

func (ctrl *CourseReminderSettingController) GetCourseReminderSetting(ctx context.Context, in *IDInput) (*Output[models.CourseReminderSetting], error) {
	setting, err := ctrl.Service.GetCourseReminderSetting(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "course reminder setting")
	}

	return output(setting), nil
}

func (ctrl *CourseReminderSettingController) PostCourseReminderSetting(ctx context.Context, in *BodyInput[dto.CourseReminderSettingDto]) (*Output[models.CourseReminderSetting], error) {
	setting := in.Body.ToModel(uuid.Nil)

	created, err := ctrl.Service.CreateCourseReminderSetting(ctx, permissions(ctx), &setting)
	if err != nil {
		return nil, dbError(err, "course reminder setting")
	}

	return output(created), nil
}

func (ctrl *CourseReminderSettingController) UpdateCourseReminderSetting(ctx context.Context, in *IDBodyInput[dto.CourseReminderSettingDto]) (*Output[models.CourseReminderSetting], error) {
	setting := in.Body.ToModel(in.ID)

	updated, err := ctrl.Service.UpdateCourseReminderSetting(ctx, permissions(ctx), &setting)
	if err != nil {
		return nil, dbError(err, "course reminder setting")
	}

	return output(updated), nil
}

func (ctrl *CourseReminderSettingController) DeleteCourseReminderSetting(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCourseReminderSetting(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "course reminder setting")
	}

	return nil, nil
}
