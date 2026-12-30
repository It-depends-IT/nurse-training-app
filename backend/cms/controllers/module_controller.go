package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type ModuleController struct {
	Service *services.ModuleService
}

func NewModuleController(service *services.ModuleService) *ModuleController {
	return &ModuleController{
		Service: service,
	}
}

func (ctrl *ModuleController) GetModules(ctx context.Context, in *dto.GetModulesParams) (*Output[[]models.Module], error) {
	modules, err := ctrl.Service.GetModules(permissions(ctx), in)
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

func (ctrl *ModuleController) PostModule(ctx context.Context, in *BodyInput[dto.ModuleDto]) (*Output[models.Module], error) {
	module := in.Body.ToModel(uuid.Nil)

	createdModule, err := ctrl.Service.CreateModule(ctx, permissions(ctx), &module)
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(createdModule), nil
}

func (ctrl *ModuleController) UpdateModule(ctx context.Context, in *IDBodyInput[dto.ModuleUpdateDto]) (*Output[models.Module], error) {
	module := in.Body.ToModel(in.ID)

	updatedModule, err := ctrl.Service.UpdateModule(ctx, permissions(ctx), &module, in.Body.IssueExistingCertificates)
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(updatedModule), nil
}

func (ctrl *ModuleController) DeleteModule(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteModule(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "module")
	}

	return nil, nil
}
