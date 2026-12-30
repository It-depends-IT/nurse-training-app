package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/models/enums"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func CourseReminderSettingRoutes(api huma.API, db *gorm.DB) {
	settingRepo := repositories.NewCourseReminderSettingRepository(db)
	settingService := services.NewCourseReminderSettingService(settingRepo)
	settingController := controllers.NewCourseReminderSettingController(settingService)

	settings := huma.NewGroup(api, "/course-reminder-settings")
	settings.UseSimpleModifier(huma.OperationTags("Course reminder settings"))
	httpapi.RequirePermission(settings, enums.PermissionResourceCourseReminders)

	huma.Register(settings, huma.Operation{
		OperationID: "GetCourseReminderSettings",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List course reminder settings",
	}, settingController.GetCourseReminderSettings)

	huma.Register(settings, huma.Operation{
		OperationID: "GetCourseReminderSetting",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a course reminder setting",
		Errors:      []int{http.StatusNotFound},
	}, settingController.GetCourseReminderSetting)

	huma.Register(settings, huma.Operation{
		OperationID: "PostCourseReminderSetting",
		Method:      http.MethodPost,
		Path:        "",
		Summary:     "Create a course reminder setting",
		Description: "A company has at most one course reminder setting: a second one is a 409. " +
			"Without one, or while it isn't enabled, the company's trainees get no reminders. " +
			"Changes apply from the next run of the reminder scheduler, within minutes.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, settingController.PostCourseReminderSetting)

	huma.Register(settings, huma.Operation{
		OperationID: "UpdateCourseReminderSetting",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a course reminder setting",
		Description: "Disabling it also stops reminders that were scheduled but not sent yet.",
		Errors:      []int{http.StatusNotFound},
	}, settingController.UpdateCourseReminderSetting)

	huma.Register(settings, huma.Operation{
		OperationID:   "DeleteCourseReminderSetting",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a course reminder setting",
		Description:   "The company's trainees get no more reminders, also none that were scheduled but not sent yet.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, settingController.DeleteCourseReminderSetting)
}
