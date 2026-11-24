package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type CaseDto struct {
	ModuleUUID         uuid.UUID      `json:"module_uuid"`
	Name               *string        `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description        *string        `json:"description,omitempty" nullable:"true"`
	Type               enums.CaseType `json:"type"`
	BackgroundText     *string        `json:"background_text,omitempty" nullable:"true"`
	EstimatedStudyTime *int32         `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	StartQuestionUUID  *uuid.UUID     `json:"start_question_uuid,omitempty" nullable:"true"`
	SortIndex          int32          `json:"sort_index"`

	Module        *ModuleDto   `json:"module,omitempty" nullable:"true"`
	StartQuestion *QuestionDto `json:"start_question,omitempty" nullable:"true"`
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
	}
}

func (in CaseDto) ToModelComplete(id uuid.UUID, module *models.Module, startQuestion *models.Question) models.Case {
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
		Module:             module,
		StartQuestion:      startQuestion,
	}
}
