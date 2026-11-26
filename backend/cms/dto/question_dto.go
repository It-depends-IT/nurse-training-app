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

func (in QuestionDto) ToModel(id uuid.UUID) models.Question {
	return models.Question{
		UUID:           id,
		CaseUUID:       in.CaseUUID,
		Description:    in.Description,
		Type:           in.Type,
		OptionSortType: in.OptionSortType,
	}
}

type CompleteQuestionDto struct {
	CaseUUID       uuid.UUID            `json:"case_uuid"`
	Description    *string              `json:"description,omitempty" nullable:"true"`
	Type           enums.QuestionType   `json:"type"`
	OptionSortType enums.OptionSortType `json:"option_sort_type"`
	Questions      []models.Question    `json:"questions" nullable:"true"`
}
