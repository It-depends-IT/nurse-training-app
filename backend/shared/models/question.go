package models

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Question struct {
	UUID           uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CaseUUID       uuid.UUID            `gorm:"type:uuid;not null;index:idx_questions_case" json:"case_uuid"`
	Description    *string              `gorm:"type:text" json:"description"`
	ImageUUID      *uuid.UUID           `gorm:"type:uuid" json:"image_uuid"`
	Type           enums.QuestionType   `gorm:"type:question_type;not null" json:"type"`
	OptionSortType enums.OptionSortType `gorm:"type:option_sort_type;not null" json:"option_sort_type"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Case  *Case  `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
	Image *Asset `gorm:"foreignKey:ImageUUID;references:UUID;constraint:OnDelete:SET NULL" json:"image,omitempty"`
}

func (Question) TableName() string { return "questions" }
