package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type ModuleIDInput struct {
	ModuleID uuid.UUID `path:"moduleId" doc:"Module UUID"`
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
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	modules, err := ctrl.Service.GetModules(userId)
	if err != nil {
		return nil, apiError(err, "module")
	}

	return output(modules), nil
}

func (ctrl *ModuleController) GetModule(ctx context.Context, in *ModuleIDInput) (*Output[models.Module], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	module, err := ctrl.Service.GetModule(userId, in.ModuleID)
	if err != nil {
		return nil, apiError(err, "module")
	}

	return output(module), nil
}
