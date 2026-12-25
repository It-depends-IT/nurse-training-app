package models

import (
	"backend/shared/models/enums"
	"backend/shared/util"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Module struct {
	UUID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"uuid"`
	DepartmentUUID     uuid.UUID `gorm:"type:uuid;not null;index:idx_modules_department" json:"department_uuid"`
	Title              *string   `gorm:"type:varchar(255)" json:"title"`
	Description        *string   `gorm:"type:text" json:"description"`
	EstimatedStudyTime *int32    `gorm:"type:integer" json:"estimated_study_time"`
	CertificateEnabled bool      `gorm:"not null;default:false" json:"certificate_enabled" doc:"Whether users receive a certificate by email once they complete every case of the module"`

	CertificateValidityMonths *int32 `gorm:"type:integer" json:"certificate_validity_months" doc:"How many months a certificate of this module is valid after it was issued. Null when certificates don't expire."`

	Status enums.ContentStatus `gorm:"type:content_status;not null;default:'CONCEPT'" json:"status" doc:"Trainees only see PUBLISHED content. CONCEPT is a draft. ARCHIVED means it was deleted."`

	CreatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:timestamp;not null;default:now()" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"type:timestamp" json:"-"`

	Department *CompanyDepartment `gorm:"foreignKey:DepartmentUUID;references:UUID;constraint:OnDelete:CASCADE" json:"department,omitempty"`
}

func (Module) TableName() string { return "modules" }

func (m Module) CertificateExpiresAt(issuedAt time.Time) *time.Time {
	if m.CertificateValidityMonths == nil {
		return nil
	}
	expiresAt := util.AddMonths(issuedAt, int(*m.CertificateValidityMonths))
	return &expiresAt
}
