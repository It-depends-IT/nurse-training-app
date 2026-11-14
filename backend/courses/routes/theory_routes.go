package routes

import (
	"backend/courses/controllers"
	"backend/courses/repositories"
	"backend/courses/services"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

func TheoryRoutes(api huma.API, db *gorm.DB) {
	theoryRepo := repositories.NewTheoryRepository(db)
	theoryService := services.NewTheoryService(theoryRepo)
	theoryController := controllers.NewTheoryController(theoryService)

	theory := huma.NewGroup(api, "/modules/{moduleId}/theory")
	theory.UseSimpleModifier(huma.OperationTags("Theory"))

	huma.Register(theory, huma.Operation{
		OperationID: "GetTheories",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List the theory of a module",
		Description: "Ordered by sort_index.",
	}, theoryController.GetTheories)

	huma.Register(theory, huma.Operation{
		OperationID: "GetTheory",
		Method:      http.MethodGet,
		Path:        "/{theoryId}",
		Summary:     "Get a theory of a module",
		Errors:      []int{http.StatusNotFound},
	}, theoryController.GetTheory)
}
