package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"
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

func (f UserCaseProgressFields) ToModel(userID, caseID uuid.UUID, status enums.CaseStatus) models.UserCaseProgress {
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
