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
	modules, err := ctrl.Service.GetModules()
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(modules), nil
}

func (ctrl *ModuleController) GetModule(ctx context.Context, in *ModuleIDInput) (*Output[models.Module], error) {
	module, err := ctrl.Service.GetModule(in.ModuleID)
	if err != nil {
		return nil, dbError(err, "module")
	}

	return output(module), nil
}
