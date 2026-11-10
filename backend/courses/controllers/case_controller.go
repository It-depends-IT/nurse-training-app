package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CaseIDInput struct {
	ModuleID uuid.UUID `path:"moduleId" doc:"Module UUID"`
	CaseID   uuid.UUID `path:"caseId" doc:"Case UUID"`
}

type CaseController struct {
	Service *services.CaseService
}

func NewCaseController(service *services.CaseService) *CaseController {
	return &CaseController{
		Service: service,
	}
}

func (ctrl *CaseController) GetCases(ctx context.Context, in *ModuleIDInput) (*Output[[]models.Case], error) {
	cases, err := ctrl.Service.GetCases(in.ModuleID)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(cases), nil
}

func (ctrl *CaseController) GetCase(ctx context.Context, in *CaseIDInput) (*Output[models.Case], error) {
	foundCase, err := ctrl.Service.GetCase(in.ModuleID, in.CaseID)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(foundCase), nil
}
