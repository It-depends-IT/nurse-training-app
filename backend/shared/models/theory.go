package models

import "github.com/google/uuid"

type Theory struct {
	UUID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	ModuleUUID         uuid.UUID `gorm:"type:uuid;not null" json:"module_uuid"`
	Name               *string   `gorm:"type:varchar(255)" json:"name"`
	Description        *string   `gorm:"type:text" json:"description"`
	EstimatedStudyTime *int32    `gorm:"type:integer" json:"estimated_study_time"`
	SortIndex          int32     `gorm:"type:integer;not null" json:"sort_index"`

	Module *Module `gorm:"foreignKey:ModuleUUID;references:UUID;constraint:OnDelete:CASCADE" json:"module,omitempty"`
}

func (Theory) TableName() string { return "theory" }
