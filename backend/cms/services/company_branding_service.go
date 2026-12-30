package services

import (
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
)

type CompanyBrandingService struct {
	Repo *repositories.CompanyBrandingRepository
}

func NewCompanyBrandingService(repo *repositories.CompanyBrandingRepository) *CompanyBrandingService {
	return &CompanyBrandingService{
		Repo: repo,
	}
}

func (s *CompanyBrandingService) GetCompanyBrandings(permissions rbac.Permissions) ([]models.CompanyBranding, error) {
	return s.Repo.GetCompanyBrandings(permissions)
}

func (s *CompanyBrandingService) GetCompanyBranding(permissions rbac.Permissions, id uuid.UUID) (models.CompanyBranding, error) {
	return s.Repo.GetCompanyBranding(permissions, id)
}

func (s *CompanyBrandingService) CreateCompanyBranding(ctx context.Context, permissions rbac.Permissions, branding *models.CompanyBranding) (models.CompanyBranding, error) {
	if err := s.checkReferences(permissions, branding); err != nil {
		return models.CompanyBranding{}, err
	}
	if err := s.Repo.CreateCompanyBranding(ctx, branding); err != nil {
		return models.CompanyBranding{}, err
	}

	return s.Repo.GetCompanyBranding(permissions, branding.UUID)
}

func (s *CompanyBrandingService) UpdateCompanyBranding(ctx context.Context, permissions rbac.Permissions, branding *models.CompanyBranding) (models.CompanyBranding, error) {
	existing, err := s.Repo.GetCompanyBranding(permissions, branding.UUID)
	if err != nil {
		return models.CompanyBranding{}, err
	}
	if existing.CompanyUUID != branding.CompanyUUID {
		return models.CompanyBranding{}, ErrBrandingCompanyChange
	}
	if err := s.checkReferences(permissions, branding); err != nil {
		return models.CompanyBranding{}, err
	}
	if err := s.Repo.UpdateCompanyBranding(ctx, permissions, branding); err != nil {
		return models.CompanyBranding{}, err
	}

	return s.Repo.GetCompanyBranding(permissions, branding.UUID)
}

func (s *CompanyBrandingService) DeleteCompanyBranding(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCompanyBranding(ctx, permissions, id)
}

func (s *CompanyBrandingService) checkReferences(permissions rbac.Permissions, branding *models.CompanyBranding) error {
	if err := s.Repo.CheckReferences(permissions, branding); err != nil {
		return err
	}

	ok, err := s.Repo.LogoInCompany(branding)
	if err != nil {
		return err
	}
	if !ok {
		return ErrLogoNotInCompany
	}
	return nil
}
