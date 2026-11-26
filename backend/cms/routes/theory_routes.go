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

func TheoryRoutes(api huma.API, db *gorm.DB) {
	theoryRepo := repositories.NewTheoryRepository(db)
	theoryService := services.NewTheoryService(theoryRepo)
	theoryController := controllers.NewTheoryController(theoryService)

	theories := huma.NewGroup(api, "/theories")
	theories.UseSimpleModifier(huma.OperationTags("Theories"))
	httpapi.RequirePermission(theories, enums.PermissionResourceTheories)

	huma.Register(theories, huma.Operation{
		OperationID: "GetTheories",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List theories",
	}, theoryController.GetTheories)

	huma.Register(theories, huma.Operation{
		OperationID: "GetTheory",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a theory",
		Errors:      []int{http.StatusNotFound},
	}, theoryController.GetTheory)

	huma.Register(theories, huma.Operation{
		OperationID:   "PostTheory",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a theory",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, theoryController.PostTheory)

	huma.Register(theories, huma.Operation{
		OperationID: "UpdateTheory",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a theory",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, theoryController.UpdateTheory)

	huma.Register(theories, huma.Operation{
		OperationID:   "DeleteTheory",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a theory",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, theoryController.DeleteTheory)
}
