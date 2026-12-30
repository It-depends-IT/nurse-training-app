package services

import (
	"backend/courses/repositories"
	"backend/shared/models"
	"backend/shared/models/enums"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CaseWithProgress struct {
	Case     models.Case
	Progress models.UserCaseProgress
}

type CaseService struct {
	Repo         *repositories.CaseRepository
	ProgressRepo *repositories.UserCaseProgressRepository
}

func NewCaseService(repo *repositories.CaseRepository, progressRepo *repositories.UserCaseProgressRepository) *CaseService {
	return &CaseService{
		Repo:         repo,
		ProgressRepo: progressRepo,
	}
}

func (s *CaseService) GetCases(userId uuid.UUID, moduleId uuid.UUID) ([]CaseWithProgress, error) {
	cases, err := s.Repo.GetCases(userId, moduleId)
	if err != nil {
		return nil, err
	}

	caseIds := make([]uuid.UUID, len(cases))
	for i, foundCase := range cases {
		caseIds[i] = foundCase.UUID
	}

	progresses, err := s.ProgressRepo.GetUserCaseProgresses(userId, caseIds)
	if err != nil {
		return nil, err
	}

	progressByCase := make(map[uuid.UUID]models.UserCaseProgress, len(progresses))
	for _, progress := range progresses {
		progressByCase[progress.CaseUUID] = progress
	}

	result := make([]CaseWithProgress, len(cases))
	for i, foundCase := range cases {
		progress, ok := progressByCase[foundCase.UUID]
		if !ok {
			progress = notStarted(userId, foundCase.UUID)
		}
		result[i] = CaseWithProgress{Case: foundCase, Progress: progress}
	}

	return result, nil
}

func (s *CaseService) GetCase(userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (CaseWithProgress, error) {
	foundCase, err := s.Repo.GetCase(userId, moduleId, id)
	if err != nil {
		return CaseWithProgress{}, err
	}

	progress, err := s.getProgress(userId, id)
	if err != nil {
		return CaseWithProgress{}, err
	}

	return CaseWithProgress{Case: foundCase, Progress: progress}, nil
}

func (s *CaseService) StartCase(ctx context.Context, userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.UserCaseProgress, error) {
	foundCase, err := s.Repo.GetCase(userId, moduleId, id)
	if err != nil {
		return models.UserCaseProgress{}, err
	}

	if foundCase.StartQuestionUUID == nil {
		return models.UserCaseProgress{}, ErrCaseHasNoQuestions
	}

	if err := s.ProgressRepo.StartUserCaseProgress(ctx, userId, id, *foundCase.StartQuestionUUID, time.Now()); err != nil {
		return models.UserCaseProgress{}, err
	}

	progress, err := s.ProgressRepo.GetUserCaseProgress(userId, id)
	if err != nil {
		return models.UserCaseProgress{}, err
	}

	if progress.Status == enums.CaseStatusCompleted {
		return models.UserCaseProgress{}, ErrCaseCompleted
	}

	return progress, nil
}

func (s *CaseService) ResetCase(ctx context.Context, userId uuid.UUID, moduleId uuid.UUID, id uuid.UUID) (models.UserCaseProgress, error) {
	foundCase, err := s.Repo.GetCase(userId, moduleId, id)
	if err != nil {
		return models.UserCaseProgress{}, err
	}

	if foundCase.StartQuestionUUID == nil {
		return models.UserCaseProgress{}, ErrCaseHasNoQuestions
	}

	if err := s.ProgressRepo.ResetUserCaseProgress(ctx, userId, id, *foundCase.StartQuestionUUID, time.Now()); err != nil {
		return models.UserCaseProgress{}, err
	}

	return s.ProgressRepo.GetUserCaseProgress(userId, id)
}

func (s *CaseService) getProgress(userId uuid.UUID, caseId uuid.UUID) (models.UserCaseProgress, error) {
	progress, err := s.ProgressRepo.GetUserCaseProgress(userId, caseId)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notStarted(userId, caseId), nil
	}

	return progress, err
}
