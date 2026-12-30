package models

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Case struct {
	UUID               uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	ModuleUUID         uuid.UUID      `gorm:"type:uuid;not null;index:idx_cases_module,priority:1" json:"module_uuid"`
	Name               *string        `gorm:"type:varchar(255)" json:"name"`
	Description        *string        `gorm:"type:text" json:"description"`
	Type               enums.CaseType `gorm:"type:case_type;not null" json:"type"`
	BackgroundText     *string        `gorm:"type:text" json:"background_text"`
	EstimatedStudyTime *int32         `gorm:"type:integer" json:"estimated_study_time"`
	StartQuestionUUID  *uuid.UUID     `gorm:"type:uuid" json:"start_question_uuid"`
	SortIndex          int32          `gorm:"type:integer;not null;index:idx_cases_module,priority:2" json:"sort_index"`

	Status enums.ContentStatus `gorm:"type:content_status;not null;default:'CONCEPT'" json:"status" doc:"Trainees only see PUBLISHED content. CONCEPT is a draft. ARCHIVED means it was deleted."`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Module        *Module   `gorm:"foreignKey:ModuleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"module,omitempty"`
	StartQuestion *Question `gorm:"foreignKey:StartQuestionUUID;references:UUID;constraint:OnDelete:SET NULL" json:"start_question,omitempty"`
}

func (Case) TableName() string { return "cases" }
