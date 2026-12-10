package dto

import (
	"backend/shared/models"
	"time"
)

type CompanyBrandingDto struct {
	models.CompanyBranding

	LogoURL          *string    `json:"logo_url" doc:"Pre-signed link to the logo image, usable without a token until logo_url_expires_at. Fetch /me again for a new one. Null when there is no logo."`
	LogoURLExpiresAt *time.Time `json:"logo_url_expires_at" doc:"When logo_url stops working. At least 5 minutes after the response."`
}
