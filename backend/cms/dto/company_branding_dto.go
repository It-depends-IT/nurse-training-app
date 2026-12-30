package dto

import (
	"backend/shared/models"
	"strings"

	"github.com/google/uuid"
)

type CompanyBrandingDto struct {
	CompanyUUID    uuid.UUID  `json:"company_uuid"`
	PrimaryColor   string     `json:"primary_color" pattern:"^#[0-9a-fA-F]{6}$" patternDescription:"hex color, like #1a2b3c" example:"#0055a4"`
	SecondaryColor string     `json:"secondary_color" pattern:"^#[0-9a-fA-F]{6}$" patternDescription:"hex color, like #1a2b3c" example:"#ffcc00"`
	LogoAssetUUID  *uuid.UUID `json:"logo_asset_uuid,omitempty" nullable:"true" doc:"An asset of the same company, uploaded with POST /assets"`
}

func (in CompanyBrandingDto) ToModel(id uuid.UUID) models.CompanyBranding {
	return models.CompanyBranding{
		UUID:           id,
		CompanyUUID:    in.CompanyUUID,
		PrimaryColor:   strings.ToLower(in.PrimaryColor),
		SecondaryColor: strings.ToLower(in.SecondaryColor),
		LogoAssetUUID:  in.LogoAssetUUID,
	}
}
