package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type CaseIDInput struct {
	ID uuid.UUID `path:"id" doc:"Case UUID"`
}

type GetCasesInput struct {
	Type      enums.CaseType `query:"type" doc:"Filter by case type"`
	SortBy    string         `query:"sortBy" doc:"Field to sort by (name, estimated_study_time, sort_index)"`
	SortOrder string         `query:"sortOrder" doc:"Sort order (asc, desc)"`
}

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

func (ctrl *CaseController) GetCases(ctx context.Context, in *GetCasesInput) (*Output[[]models.Case], error) {
	params := &dto.GetCasesParams{
		Type:      nil,
		SortBy:    in.SortBy,
		SortOrder: in.SortOrder,
	}
	if in.Type != "" {
		params.Type = &in.Type
	}
	cases, err := ctrl.Service.GetCases(permissions(ctx), params)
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
	perms := permissions(ctx)
	var module *models.Module
	var startQuestion *models.Question

	if in.Body.Module != nil {
		if !perms.Can(perms.CompanyUUID, enums.PermissionResourceModules, enums.PermissionAccessWrite) {
			return nil, huma.Error403Forbidden("insufficient permissions to create modules")
		}
		m := in.Body.Module.ToModel(uuid.New())
		if err := ctrl.ModuleService.CreateModule(perms, &m); err != nil {
			return nil, dbError(err, "module")
		}
		module = &m
		in.Body.ModuleUUID = m.UUID
	}

	if in.Body.StartQuestion != nil {
		if !perms.Can(perms.CompanyUUID, enums.PermissionResourceQuestions, enums.PermissionAccessWrite) {
			return nil, huma.Error403Forbidden("insufficient permissions to create questions")
		}
		q := in.Body.StartQuestion.ToModel(uuid.New())
		if err := ctrl.QuestionService.CreateQuestion(perms, &q); err != nil {
			return nil, dbError(err, "question")
		}
		startQuestion = &q
		in.Body.StartQuestionUUID = &q.UUID
	}

	caseModel := in.Body.ToModelComplete(uuid.New(), module, startQuestion)

	if err := ctrl.Service.CreateCase(perms, &caseModel); err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}
