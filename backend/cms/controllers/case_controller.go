package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/google/uuid"
)

type CaseInput struct {
	ModuleUUID         uuid.UUID      `json:"module_uuid"`
	Name               *string        `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description        *string        `json:"description,omitempty" nullable:"true"`
	Type               enums.CaseType `json:"type"`
	BackgroundText     *string        `json:"background_text,omitempty" nullable:"true"`
	EstimatedStudyTime *int32         `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	StartQuestionUUID  *uuid.UUID     `json:"start_question_uuid,omitempty" nullable:"true"`
	SortIndex          int32          `json:"sort_index"`
}

func (in CaseInput) model(id uuid.UUID) models.Case {
	return models.Case{
		UUID:               id,
		ModuleUUID:         in.ModuleUUID,
		Name:               in.Name,
		Description:        in.Description,
		Type:               in.Type,
		BackgroundText:     in.BackgroundText,
		EstimatedStudyTime: in.EstimatedStudyTime,
		StartQuestionUUID:  in.StartQuestionUUID,
		SortIndex:          in.SortIndex,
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

func (ctrl *CaseController) PostCase(ctx context.Context, in *BodyInput[CaseInput]) (*Output[models.Case], error) {
	caseModel := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) UpdateCase(ctx context.Context, in *IDBodyInput[CaseInput]) (*Output[models.Case], error) {
	caseModel := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return ctrl.GetCase(ctx, &IDInput{ID: in.ID})
}

func (ctrl *CaseController) DeleteCase(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCase(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "case")
	}

	return nil, nil
}
