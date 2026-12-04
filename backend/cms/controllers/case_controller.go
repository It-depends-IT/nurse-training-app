package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type CaseController struct {
	Service         *services.CaseService
	ModuleService   *services.ModuleService
	QuestionService *services.QuestionService
}

func NewCaseController(service *services.CaseService, moduleService *services.ModuleService, questionService *services.QuestionService) *CaseController {
	return &CaseController{
		Service:         service,
		ModuleService:   moduleService,
		QuestionService: questionService,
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

func (ctrl *CaseController) PostCase(ctx context.Context, in *BodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	caseModel := in.Body.ToModel(uuid.New())

	if err := ctrl.Service.CreateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) UpdateCase(ctx context.Context, in *IDBodyInput[dto.CaseDto]) (*Output[models.Case], error) {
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

func (ctrl *CaseController) PostCompleteCase(ctx context.Context, in *BodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	var module *models.Module
	var startQuestion *models.Question

	if in.Body.Module != nil {
		m := in.Body.Module.ToModel(uuid.New())
		if err := ctrl.ModuleService.CreateModule(permissions(ctx), &m); err != nil {
			return nil, dbError(err, "module")
		}
		module = &m
		in.Body.ModuleUUID = m.UUID
	}

	if in.Body.StartQuestion != nil {
		q := in.Body.StartQuestion.ToModel(uuid.New())
		if err := ctrl.QuestionService.CreateQuestion(permissions(ctx), &q); err != nil {
			return nil, dbError(err, "question")
		}
		startQuestion = &q
		in.Body.StartQuestionUUID = &q.UUID
	}

	caseModel := in.Body.ToModelComplete(uuid.New(), module, startQuestion)

	if err := ctrl.Service.CreateCase(permissions(ctx), &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}
