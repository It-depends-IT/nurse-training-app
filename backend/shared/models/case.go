package models

import (
	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type Case struct {
	UUID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	ModuleUUID         uuid.UUID      `gorm:"type:uuid;not null" json:"module_uuid"`
	Name               *string        `gorm:"type:varchar(255)" json:"name"`
	Description        *string        `gorm:"type:text" json:"description"`
	Type               enums.CaseType `gorm:"type:case_type;not null" json:"type"`
	BackgroundText     *string        `gorm:"type:text" json:"background_text"`
	EstimatedStudyTime *int32         `gorm:"type:integer" json:"estimated_study_time"`
	StartQuestionUUID  *uuid.UUID     `gorm:"type:uuid" json:"start_question_uuid"`
	SortIndex          int32          `gorm:"type:integer;not null" json:"sort_index"`

	Module        *Module   `gorm:"foreignKey:ModuleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"module,omitempty"`
	StartQuestion *Question `gorm:"foreignKey:StartQuestionUUID;references:UUID;constraint:OnDelete:SET NULL" json:"start_question,omitempty"`
}

func (Case) TableName() string { return "cases" }
