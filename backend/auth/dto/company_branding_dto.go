package dto

import "backend/shared/models"

type CompanyBrandingDto struct {
	models.CompanyBranding

	LogoURL *string `json:"logo_url" doc:"Public CDN link to the logo image, usable without a token. It changes when the logo file is replaced. Null when there is no logo."`
}
