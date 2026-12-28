package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CompanyBrandingController struct {
	Service *services.CompanyBrandingService
}

func NewCompanyBrandingController(service *services.CompanyBrandingService) *CompanyBrandingController {
	return &CompanyBrandingController{
		Service: service,
	}
}

func (ctrl *CompanyBrandingController) GetCompanyBrandings(ctx context.Context, _ *struct{}) (*Output[[]models.CompanyBranding], error) {
	brandings, err := ctrl.Service.GetCompanyBrandings(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "company branding")
	}

	return output(brandings), nil
}

func (ctrl *CompanyBrandingController) GetCompanyBranding(ctx context.Context, in *IDInput) (*Output[models.CompanyBranding], error) {
	branding, err := ctrl.Service.GetCompanyBranding(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "company branding")
	}

	return output(branding), nil
}

func (ctrl *CompanyBrandingController) PostCompanyBranding(ctx context.Context, in *BodyInput[dto.CompanyBrandingDto]) (*Output[models.CompanyBranding], error) {
	branding := in.Body.ToModel(uuid.Nil)

	created, err := ctrl.Service.CreateCompanyBranding(ctx, permissions(ctx), &branding)
	if err != nil {
		return nil, dbError(err, "company branding")
	}

	return output(created), nil
}

func (ctrl *CompanyBrandingController) UpdateCompanyBranding(ctx context.Context, in *IDBodyInput[dto.CompanyBrandingDto]) (*Output[models.CompanyBranding], error) {
	branding := in.Body.ToModel(in.ID)

	updated, err := ctrl.Service.UpdateCompanyBranding(ctx, permissions(ctx), &branding)
	if err != nil {
		return nil, dbError(err, "company branding")
	}

	return output(updated), nil
}

func (ctrl *CompanyBrandingController) DeleteCompanyBranding(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCompanyBranding(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "company branding")
	}

	return nil, nil
}
