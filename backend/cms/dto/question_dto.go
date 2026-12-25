package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type GetQuestionsParams struct {
	CaseUUID uuid.UUID `query:"case_uuid" doc:"Only questions of this case"`
}

type QuestionDto struct {
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	ImageUUID      *uuid.UUID           `json:"image_uuid,omitempty" nullable:"true" doc:"Image shown with the question: an asset uploaded with POST /assets. Any question type can have one."`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
}

type CompleteQuestionDto struct {
	UUID           uuid.UUID            `json:"uuid"`
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	ImageUUID      *uuid.UUID           `json:"image_uuid,omitempty" nullable:"true" doc:"Image shown with the question: an asset uploaded with POST /assets. Any question type can have one."`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
	Options        []models.Option      `json:"options" nullable:"false" doc:"When updating, options of this question keep their UUID, ones that are left out are deleted and ones with another UUID are created with a generated one"`
}

func (in QuestionDto) ToModel(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		ImageUUID:      in.ImageUUID,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

func (in CompleteQuestionDto) ToModel(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		ImageUUID:      in.ImageUUID,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

func FromModel(question models.Question, options []models.Option) CompleteQuestionDto {
	return CompleteQuestionDto{
		UUID:           question.UUID,
		CaseUUID:       question.CaseUUID,
		Description:    question.Description,
		ImageUUID:      question.ImageUUID,
		Type:           question.Type,
		OptionSortType: question.OptionSortType,
		Options:        options,
	}
}
