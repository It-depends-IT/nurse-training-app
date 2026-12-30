package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"

	"github.com/danielgtaylor/huma/v2"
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

func (ctrl *QuestionController) GetQuestions(ctx context.Context, in *dto.GetQuestionsParams) (*Output[[]models.Question], error) {
	questions, err := ctrl.Service.GetQuestions(permissions(ctx), in)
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

	createdQuestion, err := ctrl.Service.CreateQuestion(ctx, permissions(ctx), &question)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(createdQuestion), nil
}

func (ctrl *QuestionController) UpdateQuestion(ctx context.Context, in *IDBodyInput[dto.QuestionDto]) (*Output[models.Question], error) {
	question := in.Body.ToModel(in.ID)

	updatedQuestion, err := ctrl.Service.UpdateQuestion(ctx, permissions(ctx), &question)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(updatedQuestion), nil
}

func (ctrl *QuestionController) DeleteQuestion(ctx context.Context, in *IDInput) (*struct{}, error) {
	if err := ctrl.Service.DeleteQuestion(ctx, permissions(ctx), in.ID); err != nil {
		return nil, dbError(err, "question")
	}

	return nil, nil
}

func (ctrl *QuestionController) GetQuestionComplete(ctx context.Context, in *IDInput) (*Output[dto.CompleteQuestionDto], error) {
	perms := permissions(ctx)
	if !perms.Can(perms.CompanyUUID, enums.PermissionResourceOptions, enums.PermissionAccessRead) {
		return nil, huma.Error403Forbidden("insufficient permissions to read options")
	}

	complete, err := ctrl.Service.GetQuestionComplete(perms, in.ID)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}

func (ctrl *QuestionController) PostQuestionCompleteBulk(ctx context.Context, in *BodyInput[[]dto.CompleteQuestionDto]) (*Output[[]dto.CompleteQuestionDto], error) {
	perms := permissions(ctx)
	if !perms.Can(perms.CompanyUUID, enums.PermissionResourceOptions, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to create options")
	}

	complete, err := ctrl.Service.CreateQuestionCompleteBulk(ctx, perms, in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}

func (ctrl *QuestionController) UpdateQuestionComplete(ctx context.Context, in *IDBodyInput[dto.CompleteQuestionDto]) (*Output[dto.CompleteQuestionDto], error) {
	perms := permissions(ctx)
	if !perms.Can(perms.CompanyUUID, enums.PermissionResourceOptions, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to update options")
	}

	updatedComplete, err := ctrl.Service.UpdateQuestionComplete(ctx, perms, in.ID, &in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(updatedComplete), nil
}

func (ctrl *QuestionController) PostQuestionComplete(ctx context.Context, in *BodyInput[dto.CompleteQuestionDto]) (*Output[dto.CompleteQuestionDto], error) {
	perms := permissions(ctx)
	if !perms.Can(perms.CompanyUUID, enums.PermissionResourceOptions, enums.PermissionAccessWrite) {
		return nil, huma.Error403Forbidden("insufficient permissions to create options")
	}

	complete, err := ctrl.Service.CreateQuestionComplete(ctx, perms, in.Body)
	if err != nil {
		return nil, dbError(err, "question")
	}

	return output(complete), nil
}
