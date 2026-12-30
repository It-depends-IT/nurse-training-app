package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type QuestionService struct {
	Repo          *repositories.QuestionRepository
	OptionService *OptionService
}

func NewQuestionService(repo *repositories.QuestionRepository, optionService *OptionService) *QuestionService {
	return &QuestionService{
		Repo:          repo,
		OptionService: optionService,
	}
}

func (s *QuestionService) GetQuestions(permissions rbac.Permissions, params *dto.GetQuestionsParams) ([]models.Question, error) {
	return s.Repo.GetQuestions(permissions, params)
}

func (s *QuestionService) GetQuestion(permissions rbac.Permissions, id uuid.UUID) (models.Question, error) {
	return s.Repo.GetQuestion(permissions, id)
}

func (s *QuestionService) CreateQuestion(ctx context.Context, permissions rbac.Permissions, question *models.Question) (models.Question, error) {
	if err := s.Repo.CreateQuestion(ctx, permissions, question); err != nil {
		return models.Question{}, err
	}

	return s.Repo.GetQuestion(permissions, question.UUID)
}

func (s *QuestionService) CreateQuestionWithTx(tx *gorm.DB, permissions rbac.Permissions, question *models.Question) error {
	return s.Repo.CreateQuestionWithTx(tx, permissions, question)
}

func (s *QuestionService) UpdateQuestion(ctx context.Context, permissions rbac.Permissions, question *models.Question) (models.Question, error) {
	if err := s.Repo.UpdateQuestion(ctx, permissions, question); err != nil {
		return models.Question{}, err
	}

	return s.Repo.GetQuestion(permissions, question.UUID)
}

func (s *QuestionService) DeleteQuestion(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteQuestion(ctx, permissions, id)
}

func (s *QuestionService) UpdateQuestionComplete(ctx context.Context, permissions rbac.Permissions, id uuid.UUID, in *dto.CompleteQuestionDto) (dto.CompleteQuestionDto, error) {
	question := in.ToModel(id)

	if hasDuplicateOption(in.Options) {
		return dto.CompleteQuestionDto{}, ErrDuplicateUUID
	}
	if err := s.checkNextQuestions(s.Repo.DB, in.CaseUUID, in.Options); err != nil {
		return dto.CompleteQuestionDto{}, err
	}
	if err := s.Repo.UpdateQuestionComplete(ctx, permissions, &question, in.Options); err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	return s.GetQuestionComplete(permissions, id)
}

func (s *QuestionService) CreateQuestionComplete(ctx context.Context, permissions rbac.Permissions, in dto.CompleteQuestionDto) (dto.CompleteQuestionDto, error) {
	question := in.ToModel(uuid.Nil)

	if err := s.checkNextQuestions(s.Repo.DB, in.CaseUUID, in.Options); err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	err := s.Repo.CreateQuestionComplete(ctx, permissions, &question, in.Options)

	if err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	in.UUID = question.UUID

	return in, nil
}

func (s *QuestionService) CreateQuestionCompleteBulk(ctx context.Context, permissions rbac.Permissions, ins []dto.CompleteQuestionDto) ([]dto.CompleteQuestionDto, error) {
	results := make([]dto.CompleteQuestionDto, 0, len(ins))

	err := s.Repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, in := range ins {
			question := in.ToModel(uuid.Nil)

			if err := s.checkNextQuestions(tx, in.CaseUUID, in.Options); err != nil {
				return err
			}
			if err := s.Repo.CreateQuestionCompleteWithTx(tx, permissions, &question, in.Options); err != nil {
				return err
			}

			in.UUID = question.UUID
			results = append(results, in)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return results, nil
}

func (s *QuestionService) GetQuestionComplete(permissions rbac.Permissions, id uuid.UUID) (dto.CompleteQuestionDto, error) {
	question, err := s.Repo.GetQuestion(permissions, id)
	if err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	options, err := s.OptionService.GetOptionsByQuestion(permissions, question.UUID)
	if err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	return dto.FromModel(question, options), nil
}

func (s *QuestionService) checkNextQuestions(db *gorm.DB, caseId uuid.UUID, options []models.Option) error {
	ok, err := s.Repo.NextQuestionsInCase(db, caseId, options)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNextQuestionNotInCase
	}
	return nil
}

func hasDuplicateOption(options []models.Option) bool {
	seen := make(map[uuid.UUID]bool, len(options))
	for _, option := range options {
		if option.UUID != uuid.Nil && seen[option.UUID] {
			return true
		}
		seen[option.UUID] = true
	}
	return false
}
