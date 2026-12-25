package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"backend/shared/rbac"
	"context"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

type CaseIDInput struct {
	ID uuid.UUID `path:"id" doc:"Case UUID"`
}

type GetCasesInput struct {
	ModuleUUID uuid.UUID           `query:"module_uuid" doc:"Only cases of this module"`
	Type       enums.CaseType      `query:"type" doc:"Filter by case type"`
	Status     enums.ContentStatus `query:"status" doc:"Only cases with this status. Without it, every case except the ARCHIVED ones is returned."`
	SortBy     string              `query:"sortBy" doc:"Field to sort by (name, estimated_study_time, sort_index)"`
	SortOrder  string              `query:"sortOrder" doc:"Sort order (asc, desc)"`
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
		ModuleUUID: in.ModuleUUID,
		Type:       nil,
		Status:     in.Status,
		SortBy:     in.SortBy,
		SortOrder:  in.SortOrder,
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

	createdCase, err := ctrl.Service.CreateCase(ctx, permissions(ctx), &caseModel)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(createdCase), nil
}

func (ctrl *CaseController) UpdateCase(ctx context.Context, in *IDBodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	caseModel := in.Body.ToModel(in.ID)

	updatedCase, err := ctrl.Service.UpdateCase(ctx, permissions(ctx), &caseModel)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(updatedCase), nil
}

func (ctrl *CaseController) DeleteCase(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteCase(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "case")
	}

	return nil, nil
}

func (ctrl *CaseController) PostCompleteCase(ctx context.Context, in *BodyInput[dto.CaseDto]) (*Output[models.Case], error) {
	perms := permissions(ctx)
	if in.Body.Module != nil && !perms.Can(perms.CompanyUUID, enums.PermissionResourceModules, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to create modules")
	}
	if in.Body.StartQuestion != nil && !perms.Can(perms.CompanyUUID, enums.PermissionResourceQuestions, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to create questions")
	}

	caseModel, err := ctrl.Service.CreateCompleteCase(ctx, perms, in.Body)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(caseModel), nil
}

func (ctrl *CaseController) GetCaseComplete(ctx context.Context, in *IDInput) (*Output[dto.CompleteCaseDto], error) {
	perms := permissions(ctx)
	if !canAccessCaseContent(perms, enums.PermissionAccessRead) {
		return nil, huma.Error403Forbidden("insufficient permissions to read questions, options and terms")
	}

	complete, err := ctrl.Service.GetCaseComplete(perms, in.ID)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(complete), nil
}

func (ctrl *CaseController) UpdateCaseComplete(ctx context.Context, in *IDBodyInput[dto.CompleteCaseDto]) (*Output[dto.CompleteCaseDto], error) {
	perms := permissions(ctx)
	if !canAccessCaseContent(perms, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to update questions, options and terms")
	}

	updatedComplete, err := ctrl.Service.UpdateCaseComplete(ctx, perms, in.ID, in.Body)
	if err != nil {
		return nil, dbError(err, "case")
	}

	return output(updatedComplete), nil
}

func canAccessCaseContent(perms rbac.Permissions, access enums.PermissionAccess) bool {
	return perms.Can(perms.CompanyUUID, enums.PermissionResourceQuestions, access) &&
		perms.Can(perms.CompanyUUID, enums.PermissionResourceOptions, access) &&
		perms.Can(perms.CompanyUUID, enums.PermissionResourceTerms, access)
}
