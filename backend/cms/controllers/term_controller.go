package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type TermController struct {
	Service *services.TermService
}

func NewTermController(service *services.TermService) *TermController {
	return &TermController{
		Service: service,
	}
}

func (ctrl *TermController) GetTerms(ctx context.Context, _ *struct{}) (*Output[[]models.Term], error) {
	terms, err := ctrl.Service.GetTerms(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "term")
	}

	return output(terms), nil
}

func (ctrl *TermController) GetTerm(ctx context.Context, in *IDInput) (*Output[models.Term], error) {
	term, err := ctrl.Service.GetTerm(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "term")
	}

	return output(term), nil
}

func (ctrl *TermController) PostTerm(ctx context.Context, in *BodyInput[dto.TermDto]) (*Output[models.Term], error) {
	term := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateTerm(permissions(ctx), &term); err != nil {
		return nil, dbError(err, "term")
	}

	return output(term), nil
}

func (ctrl *TermController) UpdateTerm(ctx context.Context, in *IDBodyInput[dto.TermDto]) (*Output[models.Term], error) {
	term := in.Body.ToModel(in.ID)

	if err := ctrl.Service.UpdateTerm(permissions(ctx), &term); err != nil {
		return nil, dbError(err, "term")
	}

	return output(term), nil
}

func (ctrl *TermController) DeleteTerm(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteTerm(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "term")
	}

	return nil, nil
}
