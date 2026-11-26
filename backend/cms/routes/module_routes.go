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

func ModuleRoutes(api huma.API, db *gorm.DB) {
	moduleRepo := repositories.NewModuleRepository(db)
	moduleService := services.NewModuleService(moduleRepo)
	moduleController := controllers.NewModuleController(moduleService)

	modules := huma.NewGroup(api, "/modules")
	modules.UseSimpleModifier(huma.OperationTags("Modules"))
	httpapi.RequirePermission(modules, enums.PermissionResourceModules)

	huma.Register(modules, huma.Operation{
		OperationID: "GetModules",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List modules",
	}, moduleController.GetModules)

	huma.Register(modules, huma.Operation{
		OperationID: "GetModule",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a module",
		Errors:      []int{http.StatusNotFound},
	}, moduleController.GetModule)

	huma.Register(modules, huma.Operation{
		OperationID:   "PostModule",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a module",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, moduleController.PostModule)

	huma.Register(modules, huma.Operation{
		OperationID: "UpdateModule",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a module",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, moduleController.UpdateModule)

	huma.Register(modules, huma.Operation{
		OperationID:   "DeleteModule",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a module",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, moduleController.DeleteModule)
}
