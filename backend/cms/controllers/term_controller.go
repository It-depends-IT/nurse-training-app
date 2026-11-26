package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

type TermInput struct {
	CaseUUID    uuid.UUID `json:"case_uuid"`
	Term        *string   `json:"term,omitempty" nullable:"true" maxLength:"255"`
	Description *string   `json:"description,omitempty" nullable:"true"`
}

func (in TermInput) model(id uuid.UUID) models.Term {
	return models.Term{
		UUID:        id,
		CaseUUID:    in.CaseUUID,
		Term:        in.Term,
		Description: in.Description,
	}
}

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

func (ctrl *TermController) PostTerm(ctx context.Context, in *BodyInput[TermInput]) (*Output[models.Term], error) {
	term := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateTerm(permissions(ctx), &term); err != nil {
		return nil, dbError(err, "term")
	}

	return output(term), nil
}

func (ctrl *TermController) UpdateTerm(ctx context.Context, in *IDBodyInput[TermInput]) (*Output[models.Term], error) {
	term := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateTerm(permissions(ctx), &term); err != nil {
		return nil, dbError(err, "term")
	}

	return ctrl.GetTerm(ctx, &IDInput{ID: in.ID})
}

func (ctrl *TermController) DeleteTerm(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteTerm(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "term")
	}

	return nil, nil
}
