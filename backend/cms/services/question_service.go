package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *QuestionService) GetQuestions(permissions rbac.Permissions) ([]models.Question, error) {
	return s.Repo.GetQuestions(permissions)
}

func (s *QuestionService) GetQuestion(permissions rbac.Permissions, id uuid.UUID) (models.Question, error) {
	return s.Repo.GetQuestion(permissions, id)
}

func (s *QuestionService) CreateQuestion(permissions rbac.Permissions, question *models.Question) error {
	return s.Repo.CreateQuestion(permissions, question)
}

func (s *QuestionService) UpdateQuestion(permissions rbac.Permissions, question *models.Question) error {
	return s.Repo.UpdateQuestion(permissions, question)
}

func (s *QuestionService) DeleteQuestion(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteQuestion(permissions, id)
}

func (s *QuestionService) UpdateQuestionComplete(permissions rbac.Permissions, id uuid.UUID, in *dto.CompleteQuestionDto) (dto.CompleteQuestionDto, error) {
	question := in.ToModel(id)

	if err := s.Repo.UpdateQuestionComplete(permissions, &question, in.Options); err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	return *in, nil
}

func (s *QuestionService) CreateQuestionComplete(permissions rbac.Permissions, in dto.CompleteQuestionDto) (dto.CompleteQuestionDto, error) {
	question := in.ToModelComplete(uuid.Nil, in.Options)

	err := s.Repo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&question).Error; err != nil {
			return err
		}
		for i := range in.Options {
			in.Options[i].QuestionUUID = question.UUID
		}
		if err := tx.Create(&in.Options).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	in.UUID = question.UUID

	return in, nil
}

func (s *QuestionService) CreateQuestionCompleteBulk(permissions rbac.Permissions, ins []dto.CompleteQuestionDto) ([]dto.CompleteQuestionDto, error) {
	results := make([]dto.CompleteQuestionDto, 0, len(ins))

	err := s.Repo.DB.Transaction(func(tx *gorm.DB) error {
		for _, in := range ins {
			question := in.ToModelComplete(uuid.Nil, in.Options)

			if err := tx.Create(&question).Error; err != nil {
				return err
			}
			for i := range in.Options {
				in.Options[i].QuestionUUID = question.UUID
			}
			if err := tx.Create(&in.Options).Error; err != nil {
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

	options, err := s.OptionService.GetOptions(permissions)
	if err != nil {
		return dto.CompleteQuestionDto{}, err
	}

	var resultOptions []models.Option
	for _, opt := range options {
		if opt.QuestionUUID == question.UUID {
			resultOptions = append(resultOptions, opt)
		}
	}

	completeDto := dto.CompleteQuestionDto{
		UUID:           question.UUID,
		CaseUUID:       question.CaseUUID,
		Description:    question.Description,
		Type:           question.Type,
		OptionSortType: question.OptionSortType,
		Options:        resultOptions,
	}

	return completeDto, nil
}
