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

type CaseResponse struct {
	models.Case
	Progress models.UserCaseProgress `json:"progress" doc:"The current user's progress on the case. Has status NOT_STARTED when the user never started it."`
}

func caseResponse(result services.CaseWithProgress) CaseResponse {
	return CaseResponse{
		Case:     result.Case,
		Progress: result.Progress,
	}
}

type CaseController struct {
	Service *services.CaseService
}

func NewCaseController(service *services.CaseService) *CaseController {
	return &CaseController{
		Service: service,
	}
}

func (ctrl *CaseController) GetCases(ctx context.Context, in *ModuleIDInput) (*Output[[]CaseResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	cases, err := ctrl.Service.GetCases(userId, in.ModuleID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	response := make([]CaseResponse, len(cases))
	for i, foundCase := range cases {
		response[i] = caseResponse(foundCase)
	}

	return output(response), nil
}

func (ctrl *CaseController) GetCase(ctx context.Context, in *CaseIDInput) (*Output[CaseResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	foundCase, err := ctrl.Service.GetCase(userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(caseResponse(foundCase)), nil
}

func (ctrl *CaseController) StartCase(ctx context.Context, in *CaseIDInput) (*Output[models.UserCaseProgress], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	progress, err := ctrl.Service.StartCase(ctx, userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(progress), nil
}

func (ctrl *CaseController) ResetCase(ctx context.Context, in *CaseIDInput) (*Output[models.UserCaseProgress], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	progress, err := ctrl.Service.ResetCase(ctx, userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(progress), nil
}
