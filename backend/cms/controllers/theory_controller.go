package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type TheoryInput struct {
	ModuleUUID         uuid.UUID `json:"module_uuid"`
	Name               *string   `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description        *string   `json:"description,omitempty" nullable:"true"`
	EstimatedStudyTime *int32    `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	SortIndex          int32     `json:"sort_index"`
}

func (in TheoryInput) model(id uuid.UUID) models.Theory {
	return models.Theory{
		UUID:               id,
		ModuleUUID:         in.ModuleUUID,
		Name:               in.Name,
		Description:        in.Description,
		EstimatedStudyTime: in.EstimatedStudyTime,
		SortIndex:          in.SortIndex,
	}
}

type TheoryController struct {
	Service *services.TheoryService
}

func NewTheoryController(service *services.TheoryService) *TheoryController {
	return &TheoryController{
		Service: service,
	}
}

func (ctrl *TheoryController) GetTheories(ctx context.Context, _ *struct{}) (*Output[[]models.Theory], error) {
	theories, err := ctrl.Service.GetTheories(permissions(ctx))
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

func (ctrl *TheoryController) PostTheory(ctx context.Context, in *BodyInput[TheoryInput]) (*Output[models.Theory], error) {
	theory := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateTheory(permissions(ctx), &theory); err != nil {
		return nil, dbError(err, "theory")
	}

	return output(theory), nil
}

func (ctrl *TheoryController) UpdateTheory(ctx context.Context, in *IDBodyInput[TheoryInput]) (*Output[models.Theory], error) {
	theory := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateTheory(permissions(ctx), &theory); err != nil {
		return nil, dbError(err, "theory")
	}

	return ctrl.GetTheory(ctx, &IDInput{ID: in.ID})
}

func (ctrl *TheoryController) DeleteTheory(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteTheory(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "theory")
	}

	return nil, nil
}
