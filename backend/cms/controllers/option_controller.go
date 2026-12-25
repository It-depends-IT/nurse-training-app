package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type OptionController struct {
	Service *services.OptionService
}

func NewOptionController(service *services.OptionService) *OptionController {
	return &OptionController{
		Service: service,
	}
}

func (ctrl *OptionController) GetOptions(ctx context.Context, in *dto.GetOptionsParams) (*Output[[]models.Option], error) {
	options, err := ctrl.Service.GetOptions(permissions(ctx), in)
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(options), nil
}

func (ctrl *OptionController) GetOption(ctx context.Context, in *IDInput) (*Output[models.Option], error) {
	option, err := ctrl.Service.GetOption(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(option), nil
}

func (ctrl *OptionController) PostOption(ctx context.Context, in *BodyInput[dto.OptionDto]) (*Output[models.Option], error) {
	option := in.Body.ToModel(uuid.Nil)

	createdOption, err := ctrl.Service.CreateOption(ctx, permissions(ctx), &option)
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(createdOption), nil
}

func (ctrl *OptionController) UpdateOption(ctx context.Context, in *IDBodyInput[dto.OptionDto]) (*Output[models.Option], error) {
	option := in.Body.ToModel(in.ID)

	updatedOption, err := ctrl.Service.UpdateOption(ctx, permissions(ctx), &option)
	if err != nil {
		return nil, dbError(err, "option")
	}

	return output(updatedOption), nil
}

func (ctrl *OptionController) DeleteOption(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteOption(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "option")
	}

	return nil, nil
}
