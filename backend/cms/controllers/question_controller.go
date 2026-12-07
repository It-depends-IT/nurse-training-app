package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"

	"github.com/google/uuid"
)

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

func (ctrl *QuestionController) PostQuestion(ctx context.Context, in *BodyInput[dto.QuestionDto]) (*Output[models.Question], error) {
	question := in.Body.ToModel(uuid.Nil)

	if err := ctrl.Service.CreateQuestion(permissions(ctx), &question); err != nil {
		return nil, dbError(err, "question")
	}

	return output(question), nil
}

func (ctrl *QuestionController) UpdateQuestion(ctx context.Context, in *IDBodyInput[dto.QuestionDto]) (*Output[models.Question], error) {
	question := in.Body.ToModel(in.ID)

	if err := ctrl.Service.UpdateQuestion(permissions(ctx), &question); err != nil {
		return nil, dbError(err, "question")
	}

	return output(question), nil
}

func (ctrl *QuestionController) DeleteQuestion(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteQuestion(permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "question")
	}

	return nil, nil
}

func (ctrl *QuestionController) GetQuestionComplete(ctx context.Context, in *IDInput) (*Output[dto.CompleteQuestionDto], error) {
	complete, err := ctrl.Service.GetQuestionComplete(permissions(ctx), in.ID)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}

func (ctrl *QuestionController) PostQuestionCompleteBulk(ctx context.Context, in *BodyInput[[]dto.CompleteQuestionDto]) (*Output[[]dto.CompleteQuestionDto], error) {
	complete, err := ctrl.Service.CreateQuestionCompleteBulk(permissions(ctx), in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}

func (ctrl *QuestionController) UpdateQuestionComplete(ctx context.Context, in *IDBodyInput[dto.CompleteQuestionDto]) (*Output[dto.CompleteQuestionDto], error) {
	complete, err := ctrl.Service.UpdateQuestionComplete(permissions(ctx), in.ID, &in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}

func (ctrl *QuestionController) PostQuestionComplete(ctx context.Context, in *BodyInput[dto.CompleteQuestionDto]) (*Output[dto.CompleteQuestionDto], error) {
	complete, err := ctrl.Service.CreateQuestionComplete(permissions(ctx), in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}
