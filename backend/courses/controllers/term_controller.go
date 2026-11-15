package controllers

import (
	"backend/courses/services"
	"backend/shared/models"
	"context"
)

type TermController struct {
	Service *services.TermService
}

func NewTermController(service *services.TermService) *TermController {
	return &TermController{
		Service: service,
	}
}

func (ctrl *TermController) GetTerms(ctx context.Context, in *CaseIDInput) (*Output[[]models.Term], error) {
	userId, err := currentUserID(ctx)
	if err != nil {
		return nil, err
	}

	terms, err := ctrl.Service.GetTerms(userId, in.ModuleID, in.CaseID)
	if err != nil {
		return nil, apiError(err, "term")
	}

	return output(terms), nil
}
