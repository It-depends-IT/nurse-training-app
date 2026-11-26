package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/google/uuid"
)

type QuestionInput struct {
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
}

func (in QuestionInput) model(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

type QuestionController struct {
	Service *services.QuestionService
}

func NewQuestionController(service *services.QuestionService) *QuestionController {
	return &QuestionController{
		Service: service,
	}
}

func (ctrl *QuestionController) GetQuestions(ctx context.Context, _ *struct{}) (*Output[[]models.Question], error) {
	questions, err := ctrl.Service.GetQuestions(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(questions), nil
}

func (ctrl *QuestionController) GetQuestion(ctx context.Context, in *IDInput) (*Output[models.Question], error) {
	question, err := ctrl.Service.GetQuestion(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(question), nil
}

func (ctrl *QuestionController) PostQuestion(ctx context.Context, in *BodyInput[QuestionInput]) (*Output[models.Question], error) {
	question := in.Body.model(uuid.Nil)

	if err := ctrl.Service.CreateQuestion(permissions(ctx), &question); err != nil {
		return nil, dbError(err, "question")
	}

	return output(question), nil
}

func (ctrl *QuestionController) UpdateQuestion(ctx context.Context, in *IDBodyInput[QuestionInput]) (*Output[models.Question], error) {
	question := in.Body.model(in.ID)

	if err := ctrl.Service.UpdateQuestion(permissions(ctx), &question); err != nil {
		return nil, dbError(err, "question")
	}

	return ctrl.GetQuestion(ctx, &IDInput{ID: in.ID})
}

func (ctrl *QuestionController) DeleteQuestion(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteQuestion(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "question")
	}

	return nil, nil
}
