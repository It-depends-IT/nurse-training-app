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

const assetMaxBodyBytes = services.MaxAssetSize + 64*1024

func AssetRoutes(api huma.API, db *gorm.DB, storage services.AssetStorage, logger *slog.Logger) {
	assetRepo := repositories.NewAssetRepository(db)
	assetService := services.NewAssetService(assetRepo, storage, logger)
	assetController := controllers.NewAssetController(assetService)

	assets := huma.NewGroup(api, "/assets")
	assets.UseSimpleModifier(huma.OperationTags("Assets"))
	httpapi.RequirePermission(assets, enums.PermissionResourceAssets)

	huma.Register(assets, huma.Operation{
		OperationID: "GetAssets",
		Method:      http.MethodGet,
		Path:        "",
		Summary:     "List assets",
		Description: "Newest first. Only assets uploaded for a company are listed, not the ones the system generates.",
	}, assetController.GetAssets)

	huma.Register(assets, huma.Operation{
		OperationID: "GetAsset",
		Method:      http.MethodGet,
		Path:        "/{id}",
		Summary:     "Get an asset",
		Errors:      []int{http.StatusNotFound},
	}, assetController.GetAsset)

	huma.Register(assets, huma.Operation{
		OperationID: "DownloadAsset",
		Method:      http.MethodGet,
		Path:        "/{id}/file",
		Summary:     "Download the file of an asset",
		Description: "Responds with 503 while file storage is unavailable.",
		Responses: map[string]*huma.Response{
			"200": {
				Description: "The file",
				Content: map[string]*huma.MediaType{
					"application/octet-stream": {Schema: &huma.Schema{Type: huma.TypeString, Format: "binary"}},
				},
			},
		},
		Errors: []int{http.StatusNotFound, http.StatusServiceUnavailable},
	}, assetController.DownloadAsset)

	huma.Register(assets, huma.Operation{
		OperationID:   "PostAsset",
		Method:        http.MethodPost,
		Path:          "",
		Summary:       "Upload an asset",
		Description:   "The file type is detected from its content; the type the client declares is not trusted.",
		DefaultStatus: http.StatusCreated,
		MaxBodyBytes:  assetMaxBodyBytes,
		Errors:        []int{http.StatusRequestEntityTooLarge, http.StatusServiceUnavailable},
	}, assetController.PostAsset)

	huma.Register(assets, huma.Operation{
		OperationID:  "UpdateAsset",
		Method:       http.MethodPut,
		Path:         "/{id}",
		Summary:      "Replace the file of an asset",
		Description:  "The asset keeps its id, so whatever refers to it, like a company logo, shows the new file. company_uuid must match the asset's company.",
		MaxBodyBytes: assetMaxBodyBytes,
		Errors:       []int{http.StatusNotFound, http.StatusRequestEntityTooLarge, http.StatusServiceUnavailable},
	}, assetController.UpdateAsset)

	huma.Register(assets, huma.Operation{
		OperationID:   "DeleteAsset",
		Method:        http.MethodDelete,
		Path:          "/{id}",
		Summary:       "Delete an asset",
		Description:   "Whatever uses the asset, like a company branding, question or option, is left without an image.",
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusNotFound},
	}, assetController.DeleteAsset)
}
