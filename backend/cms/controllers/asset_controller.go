package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"
	"io"
	"mime"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type AssetUploadInput struct {
	RawBody huma.MultipartFormFiles[dto.AssetUploadForm]
}

type AssetReplaceInput struct {
	ID      uuid.UUID `path:"id" doc:"Resource UUID"`
	RawBody huma.MultipartFormFiles[dto.AssetUploadForm]
}

type AssetFileOutput struct {
	ContentType           string `header:"Content-Type"`
	ContentDisposition    string `header:"Content-Disposition"`
	ContentTypeOptions    string `header:"X-Content-Type-Options"`
	ContentSecurityPolicy string `header:"Content-Security-Policy"`
	Body                  []byte
}

type AssetController struct {
	Service *services.AssetService
}

func NewAssetController(service *services.AssetService) *AssetController {
	return &AssetController{
		Service: service,
	}
}

func (ctrl *AssetController) GetAssets(ctx context.Context, _ *struct{}) (*Output[[]models.Asset], error) {
	assets, err := ctrl.Service.GetAssets(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "asset")
	}

	return output(assets), nil
}

func (ctrl *AssetController) GetAsset(ctx context.Context, in *IDInput) (*Output[models.Asset], error) {
	asset, err := ctrl.Service.GetAsset(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "asset")
	}

	return output(asset), nil
}

func (ctrl *AssetController) DownloadAsset(ctx context.Context, in *IDInput) (*AssetFileOutput, error) {
	file, err := ctrl.Service.GetAssetFile(ctx, permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "asset")
	}

	return &AssetFileOutput{
		ContentType:           file.ContentType,
		ContentDisposition:    mime.FormatMediaType("inline", map[string]string{"filename": file.Filename}),
		ContentTypeOptions:    "nosniff",
		ContentSecurityPolicy: "default-src 'none'; sandbox",
		Body:                  file.Data,
	}, nil
}

func (ctrl *AssetController) PostAsset(ctx context.Context, in *AssetUploadInput) (*Output[models.Asset], error) {
	upload, err := readUpload(in.RawBody.Data())
	if err != nil {
		return nil, err
	}

	asset, err := ctrl.Service.CreateAsset(ctx, permissions(ctx), upload)
	if err != nil {
		return nil, dbError(err, "asset")
	}

	return output(asset), nil
}

func (ctrl *AssetController) UpdateAsset(ctx context.Context, in *AssetReplaceInput) (*Output[models.Asset], error) {
	upload, err := readUpload(in.RawBody.Data())
	if err != nil {
		return nil, err
	}

	asset, err := ctrl.Service.ReplaceAsset(ctx, permissions(ctx), in.ID, upload)
	if err != nil {
		return nil, dbError(err, "asset")
	}

	return output(asset), nil
}

func (ctrl *AssetController) DeleteAsset(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteAsset(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "asset")
	}

	return nil, nil
}

func readUpload(form *dto.AssetUploadForm) (services.AssetUpload, error) {
	defer form.File.Close()

	data, err := io.ReadAll(io.LimitReader(form.File, services.MaxAssetSize+1))
	if err != nil {
		return services.AssetUpload{}, huma.Error400BadRequest("failed to read the uploaded file")
	}

	upload := services.AssetUpload{
		CompanyUUID: form.CompanyUUID,
		Filename:    form.File.Filename,
		Data:        data,
	}
	if form.Collection != "" {
		upload.Collection = &form.Collection
	}

	return upload, nil
}
