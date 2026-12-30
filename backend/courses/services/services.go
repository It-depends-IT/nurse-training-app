package services

import (
	"backend/shared/models"
	"backend/shared/models/enums"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrCaseNotStarted     = errors.New("case has not been started")
	ErrCaseCompleted      = errors.New("case is already completed")
	ErrCaseFailed         = errors.New("case has failed, start it again to retry")
	ErrCaseHasNoQuestions = errors.New("case has no start question")
	ErrNotCurrentQuestion = errors.New("question is not the current question of this case")
	ErrOptionNotFound     = errors.New("option does not belong to this question")
	ErrNoOptionChosen     = errors.New("choose at least one option")
	ErrSingleOptionOnly   = errors.New("this question takes exactly one option")
	ErrCertificatePending = errors.New("certificate is still being generated")
)

func notStarted(userId uuid.UUID, caseId uuid.UUID) models.UserCaseProgress {
	return models.UserCaseProgress{
		UserUUID: userId,
		CaseUUID: caseId,
		Status:   enums.CaseStatusNotStarted,
	}
}

func inProgress(progress models.UserCaseProgress) bool {
	return (progress.Status == enums.CaseStatusDoing || progress.Status == enums.CaseStatusExtended) &&
		progress.CurrentQuestionUUID != nil
}
