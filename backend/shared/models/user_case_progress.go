package models

import (
	"time"

	"github.com/google/uuid"

	"backend/shared/models/enums"
)

type UserCaseProgress struct {
	UserUUID            uuid.UUID        `gorm:"type:uuid;primaryKey" json:"user_uuid"`
	CaseUUID            uuid.UUID        `gorm:"type:uuid;primaryKey" json:"case_uuid"`
	Status              enums.CaseStatus `gorm:"type:case_status;not null;default:'NOT_STARTED'" json:"status"`
	StartedAt           *time.Time       `gorm:"type:timestamp" json:"started_at"`
	Deadline            *time.Time       `gorm:"type:timestamp" json:"deadline"`
	CurrentQuestionUUID *uuid.UUID       `gorm:"type:uuid" json:"current_question_uuid"`
	CompletedAt         *time.Time       `gorm:"type:timestamp" json:"completed_at"`

	User            *User     `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Case            *Case     `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
	CurrentQuestion *Question `gorm:"foreignKey:CurrentQuestionUUID;references:UUID;constraint:OnDelete:SET NULL" json:"current_question,omitempty"`
}

func (UserCaseProgress) TableName() string { return "user_case_progress" }
