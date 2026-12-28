package controllers

import (
	"backend/cms/dto"
	"backend/cms/services"
	"backend/shared/models"
	"context"
)

type UserCaseProgressController struct {
	Service *services.UserCaseProgressService
}

func NewUserCaseProgressController(service *services.UserCaseProgressService) *UserCaseProgressController {
	return &UserCaseProgressController{
		Service: service,
	}
}

func (ctrl *UserCaseProgressController) GetUserCaseProgress(ctx context.Context, in *dto.GetUserCaseProgressParams) (*Output[[]models.UserCaseProgress], error) {
	progresses, err := ctrl.Service.GetUserCaseProgress(permissions(ctx), in)
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progresses), nil
}

func (ctrl *UserCaseProgressController) GetUserCaseProgressByID(ctx context.Context, in *dto.UserCaseProgressKey) (*Output[models.UserCaseProgress], error) {
	progress, err := ctrl.Service.GetUserCaseProgressByID(permissions(ctx), in.UserID, in.CaseID)
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progress), nil
}

func (ctrl *UserCaseProgressController) PostUserCaseProgress(ctx context.Context, in *BodyInput[dto.CreateUserCaseProgressInput]) (*Output[models.UserCaseProgress], error) {
	progress := in.Body.ToModel(in.Body.UserUUID, in.Body.CaseUUID, in.Body.Status)

	createdProgress, err := ctrl.Service.CreateUserCaseProgress(ctx, permissions(ctx), &progress)
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(createdProgress), nil
}

func (ctrl *UserCaseProgressController) UpdateUserCaseProgress(ctx context.Context, in *dto.UpdateUserCaseProgressRequest) (*Output[models.UserCaseProgress], error) {
	progress := in.Body.ToModel(in.UserID, in.CaseID, in.Body.Status)

	updatedProgress, err := ctrl.Service.UpdateUserCaseProgress(ctx, permissions(ctx), &progress)
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(updatedProgress), nil
}

func (ctrl *UserCaseProgressController) DeleteUserCaseProgress(ctx context.Context, in *dto.UserCaseProgressKey) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserCaseProgress(ctx, permissions(ctx), in.UserID, in.CaseID); err != nil {
		return nil, dbError(err, "user case progress")
	}

	return nil, nil
}
