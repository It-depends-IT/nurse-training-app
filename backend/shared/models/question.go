package models

import (
	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type Question struct {
	UUID           uuid.UUID            `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CaseUUID       uuid.UUID            `gorm:"type:uuid;not null" json:"case_uuid"`
	Description    *string              `gorm:"type:text" json:"description"`
	Type           enums.QuestionType   `gorm:"type:question_type;not null" json:"type"`
	OptionSortType enums.OptionSortType `gorm:"type:option_sort_type;not null" json:"option_sort_type"`

	Case *Case `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
}

func (Question) TableName() string { return "questions" }
