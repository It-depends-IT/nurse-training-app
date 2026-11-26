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

func CompanyDepartmentRoutes(api huma.API, db *gorm.DB) {
	departmentRepo := repositories.NewCompanyDepartmentRepository(db)
	departmentService := services.NewCompanyDepartmentService(departmentRepo)
	departmentController := controllers.NewCompanyDepartmentController(departmentService)

	companyDepartments := huma.NewGroup(api, "/company-departments")
	companyDepartments.UseSimpleModifier(huma.OperationTags("Company departments"))
	httpapi.RequirePermission(companyDepartments, enums.PermissionResourceDepartments)

	huma.Register(companyDepartments, huma.Operation{
		OperationID: "GetCompanyDepartments",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List company departments",
	}, departmentController.GetCompanyDepartments)

	huma.Register(companyDepartments, huma.Operation{
		OperationID: "GetCompanyDepartment",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a company department",
		Errors:      []int{http.StatusNotFound},
	}, departmentController.GetCompanyDepartment)

	huma.Register(companyDepartments, huma.Operation{
		OperationID:   "PostCompanyDepartment",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a company department",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, departmentController.PostCompanyDepartment)

	huma.Register(companyDepartments, huma.Operation{
		OperationID: "UpdateCompanyDepartment",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a company department",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, departmentController.UpdateCompanyDepartment)

	huma.Register(companyDepartments, huma.Operation{
		OperationID:   "DeleteCompanyDepartment",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a company department",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, departmentController.DeleteCompanyDepartment)
}
