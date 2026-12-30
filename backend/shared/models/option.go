package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Option struct {
	UUID             uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	QuestionUUID     uuid.UUID  `gorm:"type:uuid;not null;index:idx_options_question,priority:1" json:"question_uuid"`
	NextQuestionUUID *uuid.UUID `gorm:"type:uuid" json:"next_question_uuid"`
	EndsCase         bool       `gorm:"not null;default:false" json:"ends_case"`
	IsCorrect        bool       `gorm:"not null;default:false" json:"is_correct"`
	Explanation      *string    `gorm:"type:text" json:"explanation"`
	Text             *string    `gorm:"type:text" json:"text"`
	ImageUUID        *uuid.UUID `gorm:"type:uuid" json:"image_uuid"`
	SortIndex        int32      `gorm:"type:integer;not null;index:idx_options_question,priority:2" json:"sort_index"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at" readOnly:"true"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at" readOnly:"true"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Question     *Question `gorm:"foreignKey:QuestionUUID;references:UUID;constraint:OnDelete:CASCADE" json:"question,omitempty"`
	NextQuestion *Question `gorm:"foreignKey:NextQuestionUUID;references:UUID;constraint:OnDelete:SET NULL" json:"next_question,omitempty"`
	Image        *Asset    `gorm:"foreignKey:ImageUUID;references:UUID;constraint:OnDelete:SET NULL" json:"image,omitempty"`
}

func (Option) TableName() string { return "options" }
