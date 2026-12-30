package services

import (
	"backend/courses/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuestionWithOptions struct {
	Question models.Question
	Options  []models.Option
}

type SubmitResult struct {
	Progress     models.UserCaseProgress
	NextQuestion *QuestionWithOptions
	Correct      *bool
	Explanation  *string
}

type QuestionService struct {
	Repo         *repositories.QuestionRepository
	CaseRepo     *repositories.CaseRepository
	ProgressRepo *repositories.UserCaseProgressRepository
	Certificates *CertificateService
	Logger       *slog.Logger
}

func NewQuestionService(
	repo *repositories.QuestionRepository,
	caseRepo *repositories.CaseRepository,
	progressRepo *repositories.UserCaseProgressRepository,
	certificates *CertificateService,
	logger *slog.Logger,
) *QuestionService {
	return &QuestionService{
		Repo:         repo,
		CaseRepo:     caseRepo,
		ProgressRepo: progressRepo,
		Certificates: certificates,
		Logger:       logger,
	}
}

func (s *QuestionService) GetCurrentQuestion(userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID) (QuestionWithOptions, error) {
	progress, err := s.getProgressInCase(userId, moduleId, caseId)
	if err != nil {
		return QuestionWithOptions{}, err
	}

	return s.getQuestionWithOptions(caseId, *progress.CurrentQuestionUUID)
}

func (s *QuestionService) SubmitQuestion(ctx context.Context, userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID, questionId uuid.UUID, optionIds []uuid.UUID) (SubmitResult, error) {
	progress, err := s.getProgressInCase(userId, moduleId, caseId)
	if err != nil {
		return SubmitResult{}, err
	}

	if *progress.CurrentQuestionUUID != questionId {
		return SubmitResult{}, ErrNotCurrentQuestion
	}

	question, err := s.Repo.GetQuestion(caseId, questionId)
	if err != nil {
		return SubmitResult{}, err
	}

	options, err := s.Repo.GetOptions(questionId)
	if err != nil {
		return SubmitResult{}, err
	}

	answer, err := evaluateAnswer(question, options, optionIds)
	if err != nil {
		return SubmitResult{}, err
	}

	endsCase := !answer.Correct || answer.EndsCase || answer.NextQuestionUUID == nil
	passed := endsCase && answer.Correct
	switch {
	case !answer.Correct:
		err = s.ProgressRepo.FailUserCaseProgress(ctx, userId, caseId, questionId, time.Now())
	case endsCase:
		err = s.ProgressRepo.CompleteUserCaseProgress(ctx, userId, caseId, questionId, time.Now())
	default:
		err = s.ProgressRepo.MoveUserCaseProgress(ctx, userId, caseId, questionId, *answer.NextQuestionUUID)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Another request answered this question first.
		return SubmitResult{}, ErrNotCurrentQuestion
	}
	if err != nil {
		return SubmitResult{}, err
	}

	if passed {
		if err := s.Certificates.IssueIfModuleCompleted(context.WithoutCancel(ctx), userId, moduleId); err != nil {
			s.Logger.Error("failed to issue module certificate",
				"error", err, "user_uuid", userId, "module_uuid", moduleId)
		}
	}

	progress, err = s.ProgressRepo.GetUserCaseProgress(userId, caseId)
	if err != nil {
		return SubmitResult{}, err
	}

	result := SubmitResult{Progress: progress, Explanation: answer.Explanation}
	if endsCase {
		result.Correct = &answer.Correct
	}
	if progress.CurrentQuestionUUID != nil {
		next, err := s.getQuestionWithOptions(caseId, *progress.CurrentQuestionUUID)
		if err != nil {
			return SubmitResult{}, err
		}
		result.NextQuestion = &next
	}

	return result, nil
}

type answerOutcome struct {
	Correct          bool
	EndsCase         bool
	NextQuestionUUID *uuid.UUID
	Explanation      *string
}

func evaluateAnswer(question models.Question, options []models.Option, optionIds []uuid.UUID) (answerOutcome, error) {
	chosen := make(map[uuid.UUID]bool, len(optionIds))
	for _, id := range optionIds {
		chosen[id] = true
	}

	if len(chosen) == 0 {
		return answerOutcome{}, ErrNoOptionChosen
	}
	if len(chosen) > 1 && question.Type != enums.QuestionTypeMultipleAnswer {
		return answerOutcome{}, ErrSingleOptionOnly
	}

	var first *models.Option
	var correctExplanation, wrongExplanation, missedExplanation *string
	correct := true
	found := 0
	for i := range options {
		option := &options[i]
		if !chosen[option.UUID] {
			if option.IsCorrect && question.Type == enums.QuestionTypeMultipleAnswer {
				correct = false
				missedExplanation = firstNonNil(missedExplanation, option.Explanation)
			}
			continue
		}

		found++
		if first == nil {
			first = option
		}
		if option.IsCorrect {
			correctExplanation = firstNonNil(correctExplanation, option.Explanation)
		} else {
			correct = false
			wrongExplanation = firstNonNil(wrongExplanation, option.Explanation)
		}
	}
	if found != len(chosen) {
		return answerOutcome{}, ErrOptionNotFound
	}

	result := answerOutcome{
		Correct:          correct,
		EndsCase:         first.EndsCase,
		NextQuestionUUID: first.NextQuestionUUID,
		Explanation:      correctExplanation,
	}
	if !correct {
		result.Explanation = firstNonNil(wrongExplanation, missedExplanation)
	}

	return result, nil
}

func firstNonNil[T any](values ...*T) *T {
	for _, value := range values {
		if value != nil {
			return value
		}
	}
	return nil
}

func (s *QuestionService) getProgressInCase(userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID) (models.UserCaseProgress, error) {
	if _, err := s.CaseRepo.GetCase(userId, moduleId, caseId); err != nil {
		return models.UserCaseProgress{}, err
	}

	progress, err := s.ProgressRepo.GetUserCaseProgress(userId, caseId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.UserCaseProgress{}, ErrCaseNotStarted
	}
	if err != nil {
		return models.UserCaseProgress{}, err
	}

	switch {
	case progress.Status == enums.CaseStatusCompleted:
		return models.UserCaseProgress{}, ErrCaseCompleted
	case progress.Status == enums.CaseStatusFailed:
		return models.UserCaseProgress{}, ErrCaseFailed
	case !inProgress(progress):
		return models.UserCaseProgress{}, ErrCaseNotStarted
	}

	return progress, nil
}

func (s *QuestionService) getQuestionWithOptions(caseId uuid.UUID, id uuid.UUID) (QuestionWithOptions, error) {
	question, err := s.Repo.GetQuestion(caseId, id)
	if err != nil {
		return QuestionWithOptions{}, err
	}

	options, err := s.Repo.GetOptions(id)
	if err != nil {
		return QuestionWithOptions{}, err
	}

	if question.OptionSortType == enums.OptionSortTypeRandom {
		rand.Shuffle(len(options), func(i, j int) {
			options[i], options[j] = options[j], options[i]
		})
	}

	return QuestionWithOptions{Question: question, Options: options}, nil
}
