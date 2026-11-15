package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type TheoryIDInput struct {
	ModuleID uuid.UUID `path:"moduleId" doc:"Module UUID"`
	TheoryID uuid.UUID `path:"theoryId" doc:"Theory UUID"`
}

type TheoryController struct {
	Service *services.TheoryService
}

func NewTheoryController(service *services.TheoryService) *TheoryController {
	return &TheoryController{
		Service: service,
	}
}

func (ctrl *TheoryController) GetTheories(ctx context.Context, in *ModuleIDInput) (*Output[[]models.Theory], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	theories, err := ctrl.Service.GetTheories(userId, in.ModuleID)
	if err != nil {
		return nil, apiError(err, "theory")
	}

	return output(theories), nil
}

func (ctrl *TheoryController) GetTheory(ctx context.Context, in *TheoryIDInput) (*Output[models.Theory], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	theory, err := ctrl.Service.GetTheory(userId, in.ModuleID, in.TheoryID)
	if err != nil {
		return nil, apiError(err, "theory")
	}

	return output(theory), nil
}
