package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type GetModulesParams struct {
	DepartmentUUID uuid.UUID           `query:"department_uuid" doc:"Only modules of this department"`
	Status         enums.ContentStatus `query:"status" doc:"Only modules with this status. Without it, every module except the ARCHIVED ones is returned."`
}

type ModuleDto struct {
	DepartmentUUID            uuid.UUID           `json:"department_uuid"`
	Title                     *string             `json:"title,omitempty" nullable:"true" maxLength:"255"`
	Description               *string             `json:"description,omitempty" nullable:"true"`
	EstimatedStudyTime        *int32              `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	CertificateEnabled        bool                `json:"certificate_enabled,omitempty" default:"false" doc:"Email users a certificate once they complete every case of the module"`
	CertificateValidityMonths *int32              `json:"certificate_validity_months,omitempty" nullable:"true" minimum:"1" maximum:"1200" doc:"How many months a certificate is valid after it was issued. After that, users have to do every case of the module again for a new one. Leave it out when certificates don't expire. Only affects certificates issued from now on."`
	Status                    enums.ContentStatus `json:"status,omitempty" enum:"PUBLISHED,CONCEPT" doc:"Defaults to CONCEPT when creating, and to the current status when updating. Deleting archives."`
}

type ModuleUpdateDto struct {
	ModuleDto
	IssueExistingCertificates bool `json:"issue_existing_certificates,omitempty" default:"false" doc:"When certificate_enabled is true, also issue certificates to users who already completed every case of the module. Users who still have a valid one don't get another, and users whose certificate expired must have done every case again."`
}

func (in ModuleDto) ToModel(id uuid.UUID) models.Module {
	return models.Module{
		UUID:                      id,
		DepartmentUUID:            in.DepartmentUUID,
		Title:                     in.Title,
		Description:               in.Description,
		EstimatedStudyTime:        in.EstimatedStudyTime,
		CertificateEnabled:        in.CertificateEnabled,
		CertificateValidityMonths: in.CertificateValidityMonths,
		Status:                    in.Status,
	}
}
