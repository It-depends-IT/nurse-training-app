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

func OptionRoutes(api huma.API, db *gorm.DB) {
	optionRepo := repositories.NewOptionRepository(db)
	optionService := services.NewOptionService(optionRepo)
	optionController := controllers.NewOptionController(optionService)

	options := huma.NewGroup(api, "/options")
	options.UseSimpleModifier(huma.OperationTags("Options"))
	httpapi.RequirePermission(options, enums.PermissionResourceOptions)

	huma.Register(options, huma.Operation{
		OperationID: "GetOptions",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List options",
	}, optionController.GetOptions)

	huma.Register(options, huma.Operation{
		OperationID: "GetOption",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get an option",
		Errors:      []int{http.StatusNotFound},
	}, optionController.GetOption)

	huma.Register(options, huma.Operation{
		OperationID:   "PostOption",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Create an option",
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusConflict},
	}, optionController.PostOption)

	huma.Register(options, huma.Operation{
		OperationID: "UpdateOption",
		Method:      http.MethodPut,
		Path:        "/{id}",
		Summary:     "Replace an option",
		Errors:      []int{http.StatusNotFound, http.StatusConflict},
	}, optionController.UpdateOption)

	huma.Register(options, huma.Operation{
		OperationID:   "DeleteOption",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete an option",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, optionController.DeleteOption)
}
