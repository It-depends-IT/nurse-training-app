package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type GetCasesParams struct {
	ModuleUUID uuid.UUID
	Type       *enums.CaseType
	Status     enums.ContentStatus
	SortBy     string
	SortOrder  string
}

type CaseDto struct {
	ModuleUUID         uuid.UUID           `json:"module_uuid"`
	Name               *string             `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description        *string             `json:"description,omitempty" nullable:"true"`
	Type               enums.CaseType      `json:"type"`
	BackgroundText     *string             `json:"background_text,omitempty" nullable:"true"`
	EstimatedStudyTime *int32              `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	StartQuestionUUID  *uuid.UUID          `json:"start_question_uuid,omitempty" nullable:"true"`
	SortIndex          int32               `json:"sort_index"`
	Status             enums.ContentStatus `json:"status,omitempty" enum:"PUBLISHED,CONCEPT" doc:"Defaults to CONCEPT when creating, and to the current status when updating. Deleting archives."`

	Module        *ModuleDto   `json:"module,omitempty"`
	StartQuestion *QuestionDto `json:"start_question,omitempty"`
}

func (in CaseDto) ToModel(id uuid.UUID) models.Case {
	return models.Case{
		UUID:               id,
		ModuleUUID:         in.ModuleUUID,
		Name:               in.Name,
		Description:        in.Description,
		Type:               in.Type,
		BackgroundText:     in.BackgroundText,
		EstimatedStudyTime: in.EstimatedStudyTime,
		StartQuestionUUID:  in.StartQuestionUUID,
		SortIndex:          in.SortIndex,
		Status:             in.Status,
	}
}

func (in CaseDto) ToModelComplete(id uuid.UUID, module *models.Module, startQuestion *models.Question) models.Case {
	mUUID := in.ModuleUUID
	if module != nil {
		mUUID = module.UUID
	}

	var startQuestionUUID *uuid.UUID
	if startQuestion != nil {
		val := startQuestion.UUID
		startQuestionUUID = &val
	} else {
		startQuestionUUID = in.StartQuestionUUID
	}

	return models.Case{
		UUID:               id,
		ModuleUUID:         mUUID,
		Name:               in.Name,
		Description:        in.Description,
		Type:               in.Type,
		BackgroundText:     in.BackgroundText,
		EstimatedStudyTime: in.EstimatedStudyTime,
		StartQuestionUUID:  startQuestionUUID,
		SortIndex:          in.SortIndex,
		Status:             in.Status,
		Module:             module,
		StartQuestion:      startQuestion,
	}
}

type CompleteCaseDto struct {
	UUID               uuid.UUID           `json:"uuid" required:"false" doc:"Ignored when updating: the path decides which case is updated"`
	ModuleUUID         uuid.UUID           `json:"module_uuid"`
	Name               *string             `json:"name" required:"false" nullable:"true" maxLength:"255"`
	Description        *string             `json:"description" required:"false" nullable:"true"`
	Type               enums.CaseType      `json:"type"`
	BackgroundText     *string             `json:"background_text" required:"false" nullable:"true"`
	EstimatedStudyTime *int32              `json:"estimated_study_time" required:"false" nullable:"true" minimum:"0"`
	StartQuestionUUID  *uuid.UUID          `json:"start_question_uuid" required:"false" nullable:"true" doc:"One of the questions below"`
	SortIndex          int32               `json:"sort_index"`
	Status             enums.ContentStatus `json:"status,omitempty" enum:"PUBLISHED,CONCEPT" doc:"Defaults to CONCEPT when creating, and to the current status when updating. Deleting archives."`
	Questions          []CaseQuestionDto   `json:"questions" nullable:"false"`
	Terms              []CaseTermDto       `json:"terms" nullable:"false"`
}

type CaseQuestionDto struct {
	UUID           uuid.UUID            `json:"uuid" required:"false" doc:"When updating, a UUID that is not a question of this case yet creates a question. It is only used to refer to the question within the request: the question gets another UUID."`
	Description    *string              `json:"description" required:"false" nullable:"true"`
	ImageUUID      *uuid.UUID           `json:"image_uuid" required:"false" nullable:"true" doc:"Image shown with the question: an asset uploaded with POST /assets. Any question type can have one."`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
	Options        []CaseOptionDto      `json:"options" nullable:"false"`
}

type CaseOptionDto struct {
	UUID             uuid.UUID  `json:"uuid" required:"false" doc:"When updating, leave it out for a new option"`
	NextQuestionUUID *uuid.UUID `json:"next_question_uuid" required:"false" nullable:"true" doc:"One of the questions of the case. Ignored for incorrect options."`
	EndsCase         bool       `json:"ends_case" required:"false" doc:"Choosing this correct option completes the case. Incorrect options always end the case."`
	IsCorrect        bool       `json:"is_correct"`
	Explanation      *string    `json:"explanation" required:"false" nullable:"true" doc:"Feedback shown to the user when they choose this option: why it is right or wrong"`
	Text             *string    `json:"text" required:"false" nullable:"true"`
	ImageUUID        *uuid.UUID `json:"image_uuid" required:"false" nullable:"true"`
	SortIndex        int32      `json:"sort_index"`
}

type CaseTermDto struct {
	UUID        uuid.UUID `json:"uuid" required:"false" doc:"When updating, leave it out for a new term"`
	Term        *string   `json:"term" required:"false" nullable:"true" maxLength:"255"`
	Description *string   `json:"description" required:"false" nullable:"true"`
}

func (in CompleteCaseDto) ToModel(id uuid.UUID) models.Case {
	return models.Case{
		UUID:               id,
		ModuleUUID:         in.ModuleUUID,
		Name:               in.Name,
		Description:        in.Description,
		Type:               in.Type,
		BackgroundText:     in.BackgroundText,
		EstimatedStudyTime: in.EstimatedStudyTime,
		StartQuestionUUID:  in.StartQuestionUUID,
		SortIndex:          in.SortIndex,
		Status:             in.Status,
	}
}

func (in CaseQuestionDto) ToModel(id uuid.UUID, caseID uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       caseID,
		Description:    in.Description,
		ImageUUID:      in.ImageUUID,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

func (in CaseOptionDto) ToModel(id uuid.UUID, questionID uuid.UUID) models.Option {
	return models.Option{
		UUID:             id,
		QuestionUUID:     questionID,
		NextQuestionUUID: in.NextQuestionUUID,
		EndsCase:         in.EndsCase,
		IsCorrect:        in.IsCorrect,
		Explanation:      in.Explanation,
		Text:             in.Text,
		ImageUUID:        in.ImageUUID,
		SortIndex:        in.SortIndex,
	}
}

func (in CaseTermDto) ToModel(id uuid.UUID, caseID uuid.UUID) models.Term {
	return models.Term{
		UUID:        id,
		CaseUUID:    caseID,
		Term:        in.Term,
		Description: in.Description,
	}
}

func CompleteCaseFromModel(caseModel models.Case, questions []models.Question, options []models.Option, terms []models.Term) CompleteCaseDto {
	optionsOf := make(map[uuid.UUID][]CaseOptionDto, len(questions))
	for _, option := range options {
		optionsOf[option.QuestionUUID] = append(optionsOf[option.QuestionUUID], CaseOptionDto{
			UUID:             option.UUID,
			NextQuestionUUID: option.NextQuestionUUID,
			EndsCase:         option.EndsCase,
			IsCorrect:        option.IsCorrect,
			Explanation:      option.Explanation,
			Text:             option.Text,
			ImageUUID:        option.ImageUUID,
			SortIndex:        option.SortIndex,
		})
	}

	complete := CompleteCaseDto{
		UUID:               caseModel.UUID,
		ModuleUUID:         caseModel.ModuleUUID,
		Name:               caseModel.Name,
		Description:        caseModel.Description,
		Type:               caseModel.Type,
		BackgroundText:     caseModel.BackgroundText,
		EstimatedStudyTime: caseModel.EstimatedStudyTime,
		StartQuestionUUID:  caseModel.StartQuestionUUID,
		SortIndex:          caseModel.SortIndex,
		Status:             caseModel.Status,
		Questions:          make([]CaseQuestionDto, 0, len(questions)),
		Terms:              make([]CaseTermDto, 0, len(terms)),
	}
	for _, question := range questions {
		questionOptions := optionsOf[question.UUID]
		if questionOptions == nil {
			questionOptions = []CaseOptionDto{}
		}
		complete.Questions = append(complete.Questions, CaseQuestionDto{
			UUID:           question.UUID,
			Description:    question.Description,
			ImageUUID:      question.ImageUUID,
			Type:           question.Type,
			OptionSortType: question.OptionSortType,
			Options:        questionOptions,
		})
	}
	for _, term := range terms {
		complete.Terms = append(complete.Terms, CaseTermDto{
			UUID:        term.UUID,
			Term:        term.Term,
			Description: term.Description,
		})
	}

	return complete
}
