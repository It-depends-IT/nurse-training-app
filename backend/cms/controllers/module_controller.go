package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type ModuleInput struct {
	DepartmentUUID     uuid.UUID `json:"department_uuid"`
	Title              *string   `json:"title,omitempty" nullable:"true" maxLength:"255"`
	Description        *string   `json:"description,omitempty" nullable:"true"`
	EstimatedStudyTime *int32    `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	CertificateEnabled bool      `json:"certificate_enabled,omitempty" default:"false" doc:"Email users a certificate once they complete every case of the module"`
}

type ModuleUpdateInput struct {
	ModuleInput
	IssueExistingCertificates bool `json:"issue_existing_certificates,omitempty" default:"false" doc:"When certificate_enabled is true, also issue certificates to users who already completed every case of the module. Users who already have one don't get another."`
}

func (in ModuleInput) model(id uuid.UUID) models.Module {
	return models.Module{
		UUID:               id,
		DepartmentUUID:     in.DepartmentUUID,
		Title:              in.Title,
		Description:        in.Description,
		EstimatedStudyTime: in.EstimatedStudyTime,
		CertificateEnabled: in.CertificateEnabled,
	}
}

type ModuleController struct {
	Service *services.ModuleService
}

func NewModuleController(service *services.ModuleService) *ModuleController {
	return &ModuleController{
		Service: service,
	}
}

func (ctrl *ModuleController) GetModules(ctx context.Context, _ *struct{}) (*Output[[]models.Module], error) {
	modules, err := ctrl.Service.GetModules(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(modules), nil
}

func (ctrl *ModuleController) GetModule(ctx context.Context, in *IDInput) (*Output[models.Module], error) {
	module, err := ctrl.Service.GetModule(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(module), nil
}

func (ctrl *ModuleController) PostModule(ctx context.Context, in *BodyInput[ModuleInput]) (*Output[models.Module], error) {
	module := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateModule(permissions(ctx), &module); err != nil {
		return nil, dbError(err, "module")
	}

	return output(module), nil
}

func (ctrl *ModuleController) UpdateModule(ctx context.Context, in *IDBodyInput[ModuleUpdateInput]) (*Output[models.Module], error) {
	module := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateModule(permissions(ctx), &module, in.Body.IssueExistingCertificates); err != nil {
		return nil, dbError(err, "module")
	}

	return ctrl.GetModule(ctx, &IDInput{ID: in.ID})
}

func (ctrl *ModuleController) DeleteModule(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteModule(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "module")
	}

	return nil, nil
}
