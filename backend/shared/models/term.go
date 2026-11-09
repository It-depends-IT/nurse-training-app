package models

import "github.com/google/uuid"

type Term struct {
	UUID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	CaseUUID    uuid.UUID `gorm:"type:uuid;not null" json:"case_uuid"`
	Term        *string   `gorm:"type:varchar(255)" json:"term"`
	Description *string   `gorm:"type:text" json:"description"`

	Case *Case `gorm:"foreignKey:CaseUUID;references:UUID;constraint:OnDelete:CASCADE" json:"case,omitempty"`
}

func (Term) TableName() string { return "terms" }
