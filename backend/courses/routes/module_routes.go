package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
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

	huma.Register(modules, huma.Operation{
		OperationID: "GetModules",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List modules",
		Description: "Lists the modules of the departments the current user belongs to.",
	}, moduleController.GetModules)

	huma.Register(modules, huma.Operation{
		OperationID: "GetModule",
		Method:      http.MethodGet,
		Path:        "/{moduleId}",
		Summary:     "Get a module",
		Errors:      []int{http.StatusNotFound},
	}, moduleController.GetModule)
}
