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

func CompanyBrandingRoutes(api huma.API, db *gorm.DB) {
	brandingRepo := repositories.NewCompanyBrandingRepository(db)
	brandingService := services.NewCompanyBrandingService(brandingRepo)
	brandingController := controllers.NewCompanyBrandingController(brandingService)

	brandings := huma.NewGroup(api, "/company-brandings")
	brandings.UseSimpleModifier(huma.OperationTags("Company brandings"))
	httpapi.RequirePermission(brandings, enums.PermissionResourceCompanyBranding)

	huma.Register(brandings, huma.Operation{
		OperationID: "GetCompanyBrandings",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List company brandings",
	}, brandingController.GetCompanyBrandings)

	huma.Register(brandings, huma.Operation{
		OperationID: "GetCompanyBranding",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a company branding",
		Errors:      []int{http.StatusNotFound},
	}, brandingController.GetCompanyBranding)

	huma.Register(brandings, huma.Operation{
		OperationID:   "PostCompanyBranding",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a company branding",
		Description:   "A company has at most one branding: a second one is a 409.",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, brandingController.PostCompanyBranding)

	huma.Register(brandings, huma.Operation{
		OperationID: "UpdateCompanyBranding",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a company branding",
		Errors:      []int{http.StatusNotFound},
	}, brandingController.UpdateCompanyBranding)

	huma.Register(brandings, huma.Operation{
		OperationID:   "DeleteCompanyBranding",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a company branding",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, brandingController.DeleteCompanyBranding)
}
