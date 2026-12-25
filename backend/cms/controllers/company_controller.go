package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CompanyController struct {
	Service *services.CompanyService
}

func NewCompanyController(service *services.CompanyService) *CompanyController {
	return &CompanyController{
		Service: service,
	}
}

func (ctrl *CompanyController) GetCompanies(ctx context.Context, _ *struct{}) (*Output[[]models.Company], error) {
	companies, err := ctrl.Service.GetCompanies()
	if err != nil {
		return nil, dbError(err, "company")
	}

	return output(companies), nil
}

func (ctrl *CompanyController) GetCompany(ctx context.Context, in *IDInput) (*Output[models.Company], error) {
	company, err := ctrl.Service.GetCompany(in.ID)
	if err != nil {
		return nil, dbError(err, "company")
	}

	return output(company), nil
}

func (ctrl *CompanyController) PostCompany(ctx context.Context, in *BodyInput[dto.CompanyDto]) (*Output[models.Company], error) {
	company := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateCompany(ctx, &company); err != nil {
		return nil, dbError(err, "company")
	}

	return output(company), nil
}

func (ctrl *CompanyController) UpdateCompany(ctx context.Context, in *IDBodyInput[dto.CompanyDto]) (*Output[models.Company], error) {
	company := in.Body.ToModel(in.ID)

	updatedCompany, err := ctrl.Service.UpdateCompany(ctx, &company)
	if err != nil {
		return nil, dbError(err, "company")
	}

	return output(updatedCompany), nil
}

func (ctrl *CompanyController) DeleteCompany(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCompany(ctx, in.ID); err != nil {
		return nil, dbError(err, "company")
	}

	return nil, nil
}
