package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CompanyInput struct {
	Name        *string `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description *string `json:"description,omitempty" nullable:"true"`
	Domain      *string `json:"domain,omitempty" nullable:"true" maxLength:"255"`
}

func (in CompanyInput) model(id uuid.UUID) models.Company {
	return models.Company{
		UUID:        id,
		Name:        in.Name,
		Description: in.Description,
		Domain:      in.Domain,
	}
}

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

func (ctrl *CompanyController) PostCompany(ctx context.Context, in *BodyInput[CompanyInput]) (*Output[models.Company], error) {
	company := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateCompany(&company); err != nil {
		return nil, dbError(err, "company")
	}

	return output(company), nil
}

func (ctrl *CompanyController) UpdateCompany(ctx context.Context, in *IDBodyInput[CompanyInput]) (*Output[models.Company], error) {
	company := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateCompany(&company); err != nil {
		return nil, dbError(err, "company")
	}

	return ctrl.GetCompany(ctx, &IDInput{ID: in.ID})
}

func (ctrl *CompanyController) DeleteCompany(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCompany(in.ID); err != nil {
		return nil, dbError(err, "company")
	}

	return nil, nil
}
