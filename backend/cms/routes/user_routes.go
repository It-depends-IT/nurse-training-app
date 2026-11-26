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

func UserRoutes(api huma.API, db *gorm.DB) {
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	users := huma.NewGroup(api, "/users")
	users.UseSimpleModifier(huma.OperationTags("Users"))
	httpapi.RequirePermission(users, enums.PermissionResourceUsers)

	huma.Register(users, huma.Operation{
		OperationID: "GetUsers",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List users",
	}, userController.GetUsers)

	huma.Register(users, huma.Operation{
		OperationID: "GetUser",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get an user",
		Errors:      []int{http.StatusNotFound},
	}, userController.GetUser)

	huma.Register(users, huma.Operation{
		OperationID:   "PostUser",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create an user",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, userController.PostUser)

	huma.Register(users, huma.Operation{
		OperationID: "UpdateUser",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace an user",
		Description: "The company_uuid must stay the same: users can't move to another company.",
		Errors:      []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity},
	}, userController.UpdateUser)

	huma.Register(users, huma.Operation{
		OperationID:   "DeleteUser",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete an user",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, userController.DeleteUser)
}
