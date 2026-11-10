package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func CaseRoutes(api huma.API, db *gorm.DB) {
	caseRepo := repositories.NewCaseRepository(db)
	caseService := services.NewCaseService(caseRepo)
	caseController := controllers.NewCaseController(caseService)

	cases := huma.NewGroup(api, "/modules/{moduleId}/cases")
	cases.UseSimpleModifier(huma.OperationTags("Cases"))

	huma.Register(cases, huma.Operation{
		OperationID: "GetCases",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the cases of a module",
	}, caseController.GetCases)

	huma.Register(cases, huma.Operation{
		OperationID: "GetCase",
		Method:      http.MethodGet,
		Path:        "/{caseId}",
		Summary:     "Get a case of a module",
		Errors:      []int{http.StatusNotFound},
	}, caseController.GetCase)
}
