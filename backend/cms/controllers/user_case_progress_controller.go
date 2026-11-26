package controllers

import (
	"backend/cms/services"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"time"

	"github.com/google/uuid"
)

type UserCaseProgressKey struct {
	UserID uuid.UUID `path:"userId" doc:"User UUID"`
	CaseID uuid.UUID `path:"caseId" doc:"Case UUID"`
}

type UserCaseProgressFields struct {
	StartedAt           *time.Time `json:"started_at,omitempty" nullable:"true"`
	Deadline            *time.Time `json:"deadline,omitempty" nullable:"true"`
	CurrentQuestionUUID *uuid.UUID `json:"current_question_uuid,omitempty" nullable:"true"`
	CompletedAt         *time.Time `json:"completed_at,omitempty" nullable:"true"`
}

type CreateUserCaseProgressInput struct {
	UserUUID uuid.UUID        `json:"user_uuid"`
	CaseUUID uuid.UUID        `json:"case_uuid"`
	Status   enums.CaseStatus `json:"status,omitempty" doc:"Defaults to NOT_STARTED"`
	UserCaseProgressFields
}

type UpdateUserCaseProgressInput struct {
	Status enums.CaseStatus `json:"status"`
	UserCaseProgressFields
}

type UpdateUserCaseProgressRequest struct {
	UserCaseProgressKey
	Body UpdateUserCaseProgressInput
}

func (f UserCaseProgressFields) model(userID, caseID uuid.UUID, status enums.CaseStatus) models.UserCaseProgress {
	return models.UserCaseProgress{
		UserUUID:            userID,
		CaseUUID:            caseID,
		Status:              status,
		StartedAt:           f.StartedAt,
		Deadline:            f.Deadline,
		CurrentQuestionUUID: f.CurrentQuestionUUID,
		CompletedAt:         f.CompletedAt,
	}
}

type UserCaseProgressController struct {
	Service *services.UserCaseProgressService
}

func NewUserCaseProgressController(service *services.UserCaseProgressService) *UserCaseProgressController {
	return &UserCaseProgressController{
		Service: service,
	}
}

func (ctrl *UserCaseProgressController) GetUserCaseProgress(ctx context.Context, _ *struct{}) (*Output[[]models.UserCaseProgress], error) {
	progresses, err := ctrl.Service.GetUserCaseProgress(permissions(ctx))
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progresses), nil
}

func (ctrl *UserCaseProgressController) GetUserCaseProgressByID(ctx context.Context, in *UserCaseProgressKey) (*Output[models.UserCaseProgress], error) {
	progress, err := ctrl.Service.GetUserCaseProgressByID(permissions(ctx), in.UserID, in.CaseID)
	if err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progress), nil
}

func (ctrl *UserCaseProgressController) PostUserCaseProgress(ctx context.Context, in *BodyInput[CreateUserCaseProgressInput]) (*Output[models.UserCaseProgress], error) {
	progress := in.Body.model(in.Body.UserUUID, in.Body.CaseUUID, in.Body.Status)

	if err := ctrl.Service.CreateUserCaseProgress(permissions(ctx), &progress); err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progress), nil
}

func (ctrl *UserCaseProgressController) UpdateUserCaseProgress(ctx context.Context, in *UpdateUserCaseProgressRequest) (*Output[models.UserCaseProgress], error) {
	progress := in.Body.model(in.UserID, in.CaseID, in.Body.Status)

	if err := ctrl.Service.UpdateUserCaseProgress(permissions(ctx), &progress); err != nil {
		return nil, dbError(err, "user case progress")
	}

	return output(progress), nil
}

func (ctrl *UserCaseProgressController) DeleteUserCaseProgress(ctx context.Context, in *UserCaseProgressKey) (*struct{}, error) {
	if err := ctrl.Service.DeleteUserCaseProgress(permissions(ctx), in.UserID, in.CaseID); err != nil {
		return nil, dbError(err, "user case progress")
	}

	return nil, nil
}
