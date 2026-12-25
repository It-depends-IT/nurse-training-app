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

type CaseService struct {
	Repo            *repositories.CaseRepository
	ModuleService   *ModuleService
	QuestionService *QuestionService
}

func NewCaseService(repo *repositories.CaseRepository, moduleService *ModuleService, questionService *QuestionService) *CaseService {
	return &CaseService{
		Repo:            repo,
		ModuleService:   moduleService,
		QuestionService: questionService,
	}
}

func (s *CaseService) GetCases(permissions rbac.Permissions, params *dto.GetCasesParams) ([]models.Case, error) {
	return s.Repo.GetCases(permissions, params)
}

func (s *CaseService) GetCase(permissions rbac.Permissions, id uuid.UUID) (models.Case, error) {
	return s.Repo.GetCase(permissions, id)
}

func (s *CaseService) CreateCase(ctx context.Context, permissions rbac.Permissions, caseModel *models.Case) (models.Case, error) {
	if err := s.checkStartQuestion(caseModel); err != nil {
		return models.Case{}, err
	}
	if err := s.Repo.CreateCase(ctx, permissions, caseModel); err != nil {
		return models.Case{}, err
	}

	return s.Repo.GetCase(permissions, caseModel.UUID)
}

func (s *CaseService) UpdateCase(ctx context.Context, permissions rbac.Permissions, caseModel *models.Case) (models.Case, error) {
	if _, err := s.Repo.GetCase(permissions, caseModel.UUID); err != nil {
		return models.Case{}, err
	}
	if err := s.checkStartQuestion(caseModel); err != nil {
		return models.Case{}, err
	}
	if err := s.Repo.UpdateCase(ctx, permissions, caseModel); err != nil {
		return models.Case{}, err
	}

	return s.Repo.GetCase(permissions, caseModel.UUID)
}

func (s *CaseService) DeleteCase(ctx context.Context, permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCase(ctx, permissions, id)
}

func (s *CaseService) CreateCompleteCase(ctx context.Context, permissions rbac.Permissions, in dto.CaseDto) (models.Case, error) {
	var caseID uuid.UUID

	err := s.Repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var module *models.Module
		caseID = uuid.New()

		if in.Module != nil {
			m := in.Module.ToModel(uuid.New())
			if err := s.ModuleService.CreateModuleWithTx(tx, permissions, &m); err != nil {
				return err
			}
			module = &m
		}

		moduleUUID := in.ModuleUUID
		if module != nil {
			moduleUUID = module.UUID
		}
		if moduleUUID == uuid.Nil {
			return gorm.ErrForeignKeyViolated
		}

		caseModel := in.ToModelComplete(caseID, module, nil)
		caseModel.ModuleUUID = moduleUUID

		if in.StartQuestion != nil {
			caseModel.StartQuestionUUID = nil
		}

		if err := s.checkStartQuestion(&caseModel); err != nil {
			return err
		}

		if err := s.Repo.CreateCaseWithTx(tx, permissions, &caseModel); err != nil {
			return err
		}

		if in.StartQuestion != nil {
			q := in.StartQuestion.ToModel(uuid.New())
			q.CaseUUID = caseID
			if err := s.QuestionService.CreateQuestionWithTx(tx, permissions, &q); err != nil {
				return err
			}

			caseModel.StartQuestionUUID = &q.UUID
			if err := s.Repo.UpdateCaseWithTx(tx, permissions, &caseModel); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return models.Case{}, err
	}

	return s.GetCase(permissions, caseID)
}

func (s *CaseService) checkStartQuestion(caseModel *models.Case) error {
	ok, err := s.Repo.StartQuestionInCase(caseModel)
	if err != nil {
		return err
	}
	if !ok {
		return ErrStartQuestionNotInCase
	}
	return nil
}

func (s *CaseService) GetCaseComplete(permissions rbac.Permissions, id uuid.UUID) (dto.CompleteCaseDto, error) {
	caseModel, err := s.Repo.GetCase(permissions, id)
	if err != nil {
		return dto.CompleteCaseDto{}, err
	}

	content, err := s.Repo.GetCaseContent(s.Repo.DB, id)
	if err != nil {
		return dto.CompleteCaseDto{}, err
	}

	return dto.CompleteCaseFromModel(caseModel, content.Questions, content.Options, content.Terms), nil
}

func (s *CaseService) UpdateCaseComplete(ctx context.Context, permissions rbac.Permissions, id uuid.UUID, in dto.CompleteCaseDto) (dto.CompleteCaseDto, error) {
	err := s.Repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := s.Repo.LockCase(tx, permissions, id); err != nil {
			return err
		}

		stored, err := s.Repo.GetCaseContent(tx, id)
		if err != nil {
			return err
		}

		caseModel, content, err := resolveCompleteCase(id, in, stored)
		if err != nil {
			return err
		}

		return s.Repo.UpdateCaseCompleteWithTx(tx, permissions, &caseModel, content)
	})
	if err != nil {
		return dto.CompleteCaseDto{}, err
	}

	return s.GetCaseComplete(permissions, id)
}

func resolveCompleteCase(id uuid.UUID, in dto.CompleteCaseDto, stored repositories.CaseContent) (models.Case, repositories.CaseContent, error) {
	storedIds := make(map[uuid.UUID]bool)
	for _, question := range stored.Questions {
		storedIds[question.UUID] = true
	}
	for _, option := range stored.Options {
		storedIds[option.UUID] = true
	}
	for _, term := range stored.Terms {
		storedIds[term.UUID] = true
	}

	seen := make(map[uuid.UUID]bool)
	resolve := func(requested uuid.UUID) (uuid.UUID, error) {
		if requested == uuid.Nil {
			return uuid.New(), nil
		}
		if seen[requested] {
			return uuid.Nil, ErrDuplicateUUID
		}
		seen[requested] = true
		if storedIds[requested] {
			return requested, nil
		}
		return uuid.New(), nil
	}

	var content repositories.CaseContent

	questionIds := make(map[uuid.UUID]uuid.UUID, len(in.Questions))
	for _, question := range in.Questions {
		questionId, err := resolve(question.UUID)
		if err != nil {
			return models.Case{}, repositories.CaseContent{}, err
		}
		if question.UUID != uuid.Nil {
			questionIds[question.UUID] = questionId
		}
		content.Questions = append(content.Questions, question.ToModel(questionId, id))
	}

	for i, question := range in.Questions {
		for _, option := range question.Options {
			optionId, err := resolve(option.UUID)
			if err != nil {
				return models.Case{}, repositories.CaseContent{}, err
			}
			row := option.ToModel(optionId, content.Questions[i].UUID)
			if option.NextQuestionUUID != nil {
				next, ok := questionIds[*option.NextQuestionUUID]
				if !ok {
					return models.Case{}, repositories.CaseContent{}, ErrNextQuestionNotInCase
				}
				row.NextQuestionUUID = &next
			}
			content.Options = append(content.Options, row)
		}
	}

	for _, term := range in.Terms {
		termId, err := resolve(term.UUID)
		if err != nil {
			return models.Case{}, repositories.CaseContent{}, err
		}
		content.Terms = append(content.Terms, term.ToModel(termId, id))
	}

	caseModel := in.ToModel(id)
	if in.StartQuestionUUID != nil {
		start, ok := questionIds[*in.StartQuestionUUID]
		if !ok {
			return models.Case{}, repositories.CaseContent{}, ErrStartQuestionNotInCase
		}
		caseModel.StartQuestionUUID = &start
	}

	return caseModel, content, nil
}
