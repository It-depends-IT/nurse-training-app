package services

import (
	"backend/cms/dto"
	"backend/cms/repositories"
	"backend/shared/models"
	"backend/shared/rbac"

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

func (s *CaseService) CreateCase(permissions rbac.Permissions, caseModel *models.Case) (models.Case, error) {
	if err := s.checkStartQuestion(caseModel); err != nil {
		return models.Case{}, err
	}
	if err := s.Repo.CreateCase(permissions, caseModel); err != nil {
		return models.Case{}, err
	}

	return s.Repo.GetCase(permissions, caseModel.UUID)
}

func (s *CaseService) UpdateCase(permissions rbac.Permissions, caseModel *models.Case) (models.Case, error) {
	if _, err := s.Repo.GetCase(permissions, caseModel.UUID); err != nil {
		return models.Case{}, err
	}
	if err := s.checkStartQuestion(caseModel); err != nil {
		return models.Case{}, err
	}
	if err := s.Repo.UpdateCase(permissions, caseModel); err != nil {
		return models.Case{}, err
	}

	return s.Repo.GetCase(permissions, caseModel.UUID)
}

func (s *CaseService) DeleteCase(permissions rbac.Permissions, id uuid.UUID) error {
	return s.Repo.DeleteCase(permissions, id)
}

func (s *CaseService) CreateCompleteCase(permissions rbac.Permissions, in dto.CaseDto) (models.Case, error) {
	var caseID uuid.UUID

	err := s.Repo.DB.Transaction(func(tx *gorm.DB) error {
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
