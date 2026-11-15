package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func TermRoutes(api huma.API, db *gorm.DB) {
	termRepo := repositories.NewTermRepository(db)
	termService := services.NewTermService(termRepo)
	termController := controllers.NewTermController(termService)

	terms := huma.NewGroup(api, "/modules/{moduleId}/cases/{caseId}/terms")
	terms.UseSimpleModifier(huma.OperationTags("Terms"))

	huma.Register(terms, huma.Operation{
		OperationID: "GetTerms",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the terms of a case",
		Description: "The glossary of the case, ordered alphabetically.",
	}, termController.GetTerms)
}
