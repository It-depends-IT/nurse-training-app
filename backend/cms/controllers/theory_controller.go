package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type TheoryController struct {
	Service *services.TheoryService
}

func NewTheoryController(service *services.TheoryService) *TheoryController {
	return &TheoryController{
		Service: service,
	}
}

func (ctrl *TheoryController) GetTheories(ctx context.Context, in *dto.GetTheoriesParams) (*Output[[]models.Theory], error) {
	theories, err := ctrl.Service.GetTheories(permissions(ctx), in)
	if err != nil {
		return nil, dbError(err, "theory")
	}

	return output(theories), nil
}

func (ctrl *TheoryController) GetTheory(ctx context.Context, in *IDInput) (*Output[models.Theory], error) {
	theory, err := ctrl.Service.GetTheory(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "theory")
	}

	return output(theory), nil
}

func (ctrl *TheoryController) PostTheory(ctx context.Context, in *BodyInput[dto.TheoryDto]) (*Output[models.Theory], error) {
	theory := in.Body.ToModel(uuid.Nil)

	createdTheory, err := ctrl.Service.CreateTheory(ctx, permissions(ctx), &theory)
	if err != nil {
		return nil, dbError(err, "theory")
	}

	return output(createdTheory), nil
}

func (ctrl *TheoryController) UpdateTheory(ctx context.Context, in *IDBodyInput[dto.TheoryDto]) (*Output[models.Theory], error) {
	theory := in.Body.ToModel(in.ID)

	updatedTheory, err := ctrl.Service.UpdateTheory(ctx, permissions(ctx), &theory)
	if err != nil {
		return nil, dbError(err, "theory")
	}

	return output(updatedTheory), nil
}

func (ctrl *TheoryController) DeleteTheory(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteTheory(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "theory")
	}

	return nil, nil
}
