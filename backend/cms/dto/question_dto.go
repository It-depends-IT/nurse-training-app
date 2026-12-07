package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type QuestionDto struct {
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
}

type CompleteQuestionDto struct {
	UUID           uuid.UUID            `json:"uuid"`
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
	Options        []models.Option      `json:"options" nullable:"true"`
}

func (in QuestionDto) ToModel(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

func (in CompleteQuestionDto) ToModel(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

func (in CompleteQuestionDto) ToModelComplete(id uuid.UUID, options []models.Option) CompleteQuestionDto {
	return CompleteQuestionDto{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
		Options:        options,
	}
}
