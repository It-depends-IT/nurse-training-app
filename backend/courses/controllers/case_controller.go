package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/google/uuid"
)

type CaseIDInput struct {
	ModuleID uuid.UUID `path:"moduleId" doc:"Module UUID"`
	CaseID   uuid.UUID `path:"caseId" doc:"Case UUID"`
}

type GetCasesInput struct {
	ModuleID  uuid.UUID       `path:"moduleId" doc:"Module UUID"`
	Type      *enums.CaseType `query:"type" doc:"Filter by case type"`
	SortBy    string          `query:"sortBy" doc:"Field to sort by (name, estimated_study_time, sort_index)"`
	SortOrder string          `query:"sortOrder" doc:"Sort order (asc, desc)"`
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

func (ctrl *CaseController) GetCases(ctx context.Context, in *GetCasesInput) (*Output[[]CaseResponse], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	params := &services.GetCasesParams{
		ModuleID:  in.ModuleID,
		Type:      in.Type,
		SortBy:    in.SortBy,
		SortOrder: in.SortOrder,
	}
	cases, err := ctrl.Service.GetCases(userId, params)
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

	progress, err := ctrl.Service.StartCase(userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "case")
	}

	return output(progress), nil
}
