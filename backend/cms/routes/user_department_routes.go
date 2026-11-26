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

// UserDepartmentRoutes has no update operation: a membership consists of its
// two keys only, so it is created or deleted.
func UserDepartmentRoutes(api huma.API, db *gorm.DB) {
	repo := repositories.NewUserDepartmentRepository(db)
	svc := services.NewUserDepartmentService(repo)
	ctrl := controllers.NewUserDepartmentController(svc)

	departments := huma.NewGroup(api, "/user-departments")
	departments.UseSimpleModifier(huma.OperationTags("User departments"))
	httpapi.RequirePermission(departments, enums.PermissionResourceUserDepartments)

	huma.Register(departments, huma.Operation{
		OperationID: "GetUserDepartments",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List user departments",
	}, ctrl.GetUserDepartments)

	huma.Register(departments, huma.Operation{
		OperationID: "GetUserDepartmentByID",
		Method:      http.MethodGet,
		Path:        "/{userId}/{departmentId}",
		Summary:     "Get a user's department membership",
		Errors:      []int{http.StatusNotFound},
	}, ctrl.GetUserDepartmentByID)

	huma.Register(departments, huma.Operation{
		OperationID:   "PostUserDepartment",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Add a user to a department",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, ctrl.PostUserDepartment)

	huma.Register(departments, huma.Operation{
		OperationID:   "DeleteUserDepartment",
		Method:        http.MethodDelete,
		Path:          "/{userId}/{departmentId}",
		Summary:       "Remove a user from a department",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, ctrl.DeleteUserDepartment)
}
