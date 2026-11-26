package services

import (
	"backend/courses/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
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

func (s *QuestionService) SubmitQuestion(userId uuid.UUID, moduleId uuid.UUID, caseId uuid.UUID, questionId uuid.UUID, optionId uuid.UUID) (SubmitResult, error) {
	progress, err := s.getProgressInCase(userId, moduleId, caseId)
	if err != nil {
		return SubmitResult{}, err
	}

	if *progress.CurrentQuestionUUID != questionId {
		return SubmitResult{}, ErrNotCurrentQuestion
	}

	option, err := s.Repo.GetOption(questionId, optionId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return SubmitResult{}, ErrOptionNotFound
	}
	if err != nil {
		return SubmitResult{}, err
	}

	endsCase := !option.IsCorrect || option.EndsCase || option.NextQuestionUUID == nil
	passed := endsCase && option.IsCorrect
	switch {
	case !option.IsCorrect:
		err = s.ProgressRepo.FailUserCaseProgress(userId, caseId, questionId, time.Now())
	case endsCase:
		err = s.ProgressRepo.CompleteUserCaseProgress(userId, caseId, questionId, time.Now())
	default:
		err = s.ProgressRepo.MoveUserCaseProgress(userId, caseId, questionId, *option.NextQuestionUUID)
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Another request answered this question first.
		return SubmitResult{}, ErrNotCurrentQuestion
	}
	if err != nil {
		return SubmitResult{}, err
	}

	if passed {
		if err := s.Certificates.IssueIfModuleCompleted(userId, moduleId); err != nil {
			s.Logger.Error("failed to issue module certificate",
				"error", err, "user_uuid", userId, "module_uuid", moduleId)
		}
	}

	progress, err = s.ProgressRepo.GetUserCaseProgress(userId, caseId)
	if err != nil {
		return SubmitResult{}, err
	}

	result := SubmitResult{Progress: progress}
	if endsCase {
		result.Correct = &option.IsCorrect
	}
	if !option.IsCorrect {
		result.Explanation = option.Explanation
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
