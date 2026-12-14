package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Term struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CaseUUID    uuid.UUID `gorm:"type:uuid;not null;index:idx_terms_case" json:"case_uuid"`
	Term        *string   `gorm:"type:varchar(255)" json:"term"`
	Description *string   `gorm:"type:text" json:"description"`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Case *Case `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
}

func (Term) TableName() string { return "terms" }
