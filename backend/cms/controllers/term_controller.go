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

func (ctrl *TermController) GetTerms(ctx context.Context, in *dto.GetTermsParams) (*Output[[]models.Term], error) {
	terms, err := ctrl.Service.GetTerms(permissions(ctx), in)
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

	createdTerm, err := ctrl.Service.CreateTerm(ctx, permissions(ctx), &term)
	if err != nil {
		return nil, dbError(err, "term")
	}

	return output(createdTerm), nil
}

func (ctrl *TermController) UpdateTerm(ctx context.Context, in *IDBodyInput[dto.TermDto]) (*Output[models.Term], error) {
	term := in.Body.ToModel(in.ID)

	updatedTerm, err := ctrl.Service.UpdateTerm(ctx, permissions(ctx), &term)
	if err != nil {
		return nil, dbError(err, "term")
	}

	return output(updatedTerm), nil
}

func (ctrl *TermController) DeleteTerm(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteTerm(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "term")
	}

	return nil, nil
}
