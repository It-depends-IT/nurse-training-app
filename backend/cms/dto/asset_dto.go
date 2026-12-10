package dto

import (
	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type AssetUploadForm struct {
	File        huma.FormFile `form:"file" contentType:"image/png,image/jpeg,image/gif,image/webp" required:"true" doc:"The image, at most 10 MiB. PNG, JPEG, GIF and WebP are accepted."`
	CompanyUUID uuid.UUID     `form:"company_uuid" required:"true" doc:"The company the asset belongs to"`
	Collection  string        `form:"collection" required:"false" maxLength:"255" doc:"Free-form group, like logos. Defaults to assets."`
}
