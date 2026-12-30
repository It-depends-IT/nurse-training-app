package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type GetCompanyDepartmentsParams struct {
	CompanyUUID uuid.UUID `query:"company_uuid" doc:"Only departments of this company"`
}

type CompanyDepartmentDto struct {
	Name        *string   `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description *string   `json:"description,omitempty" nullable:"true"`
	CompanyUUID uuid.UUID `json:"company_uuid"`
}

func (in CompanyDepartmentDto) ToModel(id uuid.UUID) models.CompanyDepartment {
	return models.CompanyDepartment{
		UUID:        id,
		Name:        in.Name,
		Description: in.Description,
		CompanyUUID: in.CompanyUUID,
	}
}
