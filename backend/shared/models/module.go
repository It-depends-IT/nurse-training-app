package models

import "github.com/google/uuid"

type Module struct {
	UUID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	DepartmentUUID     uuid.UUID `gorm:"type:uuid;not null" json:"department_uuid"`
	Title              *string   `gorm:"type:varchar(255)" json:"title"`
	Description        *string   `gorm:"type:text" json:"description"`
	EstimatedStudyTime *int32    `gorm:"type:integer" json:"estimated_study_time"`
	CertificateEnabled bool      `gorm:"not null;default:false" json:"certificate_enabled" doc:"Whether users receive a certificate by email once they complete every case of the module"`

	Department *CompanyDepartment `gorm:"foreignKey:DepartmentUUID;references:UUID;constraint:OnDelete:CASCADE" json:"department,omitempty"`
}

func (Module) TableName() string { return "modules" }
