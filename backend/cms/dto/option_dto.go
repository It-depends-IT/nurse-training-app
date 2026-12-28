package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type GetOptionsParams struct {
	QuestionUUID uuid.UUID `query:"question_uuid" doc:"Only options of this question"`
}

type OptionDto struct {
	QuestionUUID     uuid.UUID  `json:"question_uuid"`
	NextQuestionUUID *uuid.UUID `json:"next_question_uuid,omitempty" nullable:"true" doc:"Question that follows when this correct option is chosen. Ignored for incorrect options."`
	EndsCase         bool       `json:"ends_case,omitempty" doc:"Choosing this correct option completes the case. Incorrect options always end the case."`
	IsCorrect        bool       `json:"is_correct" doc:"Whether this option is a correct answer. Choosing an incorrect option ends the case immediately."`
	Explanation      *string    `json:"explanation,omitempty" nullable:"true" doc:"Feedback shown to the user when they choose this option: why it is right or wrong. For a MULTIPLE_ANSWER question, that of a correct option is also shown when the user missed it."`
	Text             *string    `json:"text,omitempty" nullable:"true"`
	ImageUUID        *uuid.UUID `json:"image_uuid,omitempty" nullable:"true"`
	SortIndex        int32      `json:"sort_index"`
}

func (in OptionDto) ToModel(id uuid.UUID) models.Option {
	return models.Option{
		UUID:             id,
		QuestionUUID:     in.QuestionUUID,
		NextQuestionUUID: in.NextQuestionUUID,
		EndsCase:         in.EndsCase,
		IsCorrect:        in.IsCorrect,
		Explanation:      in.Explanation,
		Text:             in.Text,
		ImageUUID:        in.ImageUUID,
		SortIndex:        in.SortIndex,
	}
}
