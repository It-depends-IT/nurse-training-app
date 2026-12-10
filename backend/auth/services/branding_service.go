package services

import (
	"backend/auth/repositories"
	"backend/shared/models"

	"github.com/google/uuid"
)

type LogoLinks interface {
	URL(key string) string
}

type Branding struct {
	models.CompanyBranding
	LogoURL *string
}

type BrandingService struct {
	Repo  *repositories.CompanyBrandingRepository
	Links LogoLinks
}

func NewBrandingService(repo *repositories.CompanyBrandingRepository, links LogoLinks) *BrandingService {
	return &BrandingService{
		Repo:  repo,
		Links: links,
	}
}

func (s *BrandingService) GetBranding(companyId uuid.UUID) (*Branding, error) {
	branding, err := s.Repo.GetCompanyBranding(companyId)
	if err != nil || branding == nil {
		return nil, err
	}

	result := &Branding{CompanyBranding: *branding}

	asset := branding.LogoAsset
	if asset == nil || asset.Path == nil {
		return result, nil
	}

	url := s.Links.URL(*asset.Path)
	result.LogoURL = &url
	return result, nil
}
