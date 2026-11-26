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

func TermRoutes(api huma.API, db *gorm.DB) {
	termRepo := repositories.NewTermRepository(db)
	termService := services.NewTermService(termRepo)
	termController := controllers.NewTermController(termService)

	terms := huma.NewGroup(api, "/terms")
	terms.UseSimpleModifier(huma.OperationTags("Terms"))
	httpapi.RequirePermission(terms, enums.PermissionResourceTerms)

	huma.Register(terms, huma.Operation{
		OperationID: "GetTerms",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List terms",
	}, termController.GetTerms)

	huma.Register(terms, huma.Operation{
		OperationID: "GetTerm",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get a term",
		Errors:      []int{http.StatusNotFound},
	}, termController.GetTerm)

	huma.Register(terms, huma.Operation{
		OperationID:   "PostTerm",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create a term",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, termController.PostTerm)

	huma.Register(terms, huma.Operation{
		OperationID: "UpdateTerm",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace a term",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, termController.UpdateTerm)

	huma.Register(terms, huma.Operation{
		OperationID:   "DeleteTerm",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete a term",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, termController.DeleteTerm)
}
