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

func UserCaseProgressRoutes(api huma.API, db *gorm.DB) {
	repo := repositories.NewUserCaseProgressRepository(db)
	svc := services.NewUserCaseProgressService(repo)
	ctrl := controllers.NewUserCaseProgressController(svc)

	progress := huma.NewGroup(api, "/user-case-progress")
	progress.UseSimpleModifier(huma.OperationTags("User case progress"))
	httpapi.RequirePermission(progress, enums.PermissionResourceUserCaseProgress)

	huma.Register(progress, huma.Operation{
		OperationID: "GetUserCaseProgress",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List user case progress",
	}, ctrl.GetUserCaseProgress)

	huma.Register(progress, huma.Operation{
		OperationID: "GetUserCaseProgressByID",
		Method:      http.MethodGet,
		Path:        "/{userId}/{caseId}",
		Summary:     "Get a user's progress on a case",
		Errors:      []int{http.StatusNotFound},
	}, ctrl.GetUserCaseProgressByID)

	huma.Register(progress, huma.Operation{
		OperationID:   "PostUserCaseProgress",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a user's progress on a case",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, ctrl.PostUserCaseProgress)

	huma.Register(progress, huma.Operation{
		OperationID: "UpdateUserCaseProgress",
		Method:      http.MethodPut,
		Path:        "/{userId}/{caseId}",
		Summary:     "Replace a user's progress on a case",
		Errors:      []int{http.StatusNotFound},
	}, ctrl.UpdateUserCaseProgress)

	huma.Register(progress, huma.Operation{
		OperationID:   "DeleteUserCaseProgress",
		Method:        http.MethodDelete,
		Path:          "/{userId}/{caseId}",
		Summary:       "Delete a user's progress on a case",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, ctrl.DeleteUserCaseProgress)
}
