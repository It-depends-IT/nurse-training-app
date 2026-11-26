package routes

import (
	"backend/cms/controllers"
	"backend/cms/repositories"
	"backend/cms/services"
	"backend/shared/httpapi"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func CompanyRoutes(api huma.API, db *gorm.DB) {
	companyRepo := repositories.NewCompanyRepository(db)
	companyService := services.NewCompanyService(companyRepo)
	companyController := controllers.NewCompanyController(companyService)

	companies := huma.NewGroup(api, "/companies")
	companies.UseSimpleModifier(huma.OperationTags("Companies"))
	httpapi.RequireGeneralAdmin(companies)

	huma.Register(companies, huma.Operation{
		OperationID: "GetCompanies",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List companies",
	}, companyController.GetCompanies)

	huma.Register(companies, huma.Operation{
		OperationID: "GetCompany",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a company",
		Errors:      []int{http.StatusNotFound},
	}, companyController.GetCompany)

	huma.Register(companies, huma.Operation{
		OperationID:   "PostCompany",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a company",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, companyController.PostCompany)

	huma.Register(companies, huma.Operation{
		OperationID: "UpdateCompany",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a company",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, companyController.UpdateCompany)

	huma.Register(companies, huma.Operation{
		OperationID:   "DeleteCompany",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a company",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, companyController.DeleteCompany)
}
