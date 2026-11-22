package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"

	"github.com/google/uuid"
)

type CaseController struct {
	Service *services.CaseService
}

func NewCaseController(service *services.CaseService) *CaseController {
	return &CaseController{
		Service: service,
	}
}

func (ctrl *CaseController) GetCases(ctx context.Context, _ *struct{}) (*Output[[]models.Case], error) {
	cases, err := ctrl.Service.GetCases(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(cases), nil
}

func (ctrl *CaseController) GetCase(ctx context.Context, in *IDInput) (*Output[models.Case], error) {
	caseModel, err := ctrl.Service.GetCase(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) PostCase(in *BodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	caseModel := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) UpdateCase(in *IDBodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	caseModel := in.Body.ToModel(in.ID)

	if err := ctrl.Service.UpdateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) DeleteCase(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCase(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "case")
	}

	return nil, nil
}
