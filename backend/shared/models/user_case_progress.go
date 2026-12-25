package models

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type UserCaseProgress struct {
	UserUUID            uuid.UUID        `gorm:"type:uuid;primaryKey" json:"user_uuid"`
	CaseUUID            uuid.UUID        `gorm:"type:uuid;primaryKey" json:"case_uuid"`
	Status              enums.CaseStatus `gorm:"type:case_status;not null;default:'NOT_STARTED'" json:"status" doc:"COMPLETED when the case was passed: reset it to do it again. It goes back to NOT_STARTED when the certificate it earned expires. FAILED when a wrong answer ended it: the case has to be retried by starting or resetting it."`
	StartedAt           *time.Time       `gorm:"type:timestamp" json:"started_at"`
	Deadline            *time.Time       `gorm:"type:timestamp" json:"deadline"`
	CurrentQuestionUUID *uuid.UUID       `gorm:"type:uuid" json:"current_question_uuid"`
	CompletedAt         *time.Time       `gorm:"type:timestamp" json:"completed_at"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at,omitzero"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at,omitzero"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	User            *User     `gorm:"foreignKey:UserUUID;references:UUID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Case            *Case     `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
	CurrentQuestion *Question `gorm:"foreignKey:CurrentQuestionUUID;references:UUID;constraint:OnDelete:SET NULL" json:"current_question,omitempty"`
}

func (UserCaseProgress) TableName() string { return "user_case_progress" }
