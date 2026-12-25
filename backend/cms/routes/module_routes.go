package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/models/enums"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func ModuleRoutes(api huma.API, db *gorm.DB, publisher services.CertificatePublisher, logger *slog.Logger) {
	moduleRepo := repositories.NewModuleRepository(db)
	certificateRepo := repositories.NewCertificateRepository(db)
	certificateService := services.NewCertificateService(certificateRepo, publisher)
	moduleService := services.NewModuleService(moduleRepo, certificateService, logger)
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
		Description: "Enabling certificates only affects users who complete the module from now on, " +
			"unless issue_existing_certificates is true: then users who already completed it are issued one as well. " +
			"Changing certificate_validity_months doesn't change the expiry date of certificates that were already issued.",
		Errors: []int{http.StatusNotFound, http.StatusConflict},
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
