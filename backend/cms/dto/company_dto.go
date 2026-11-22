package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type CompanyDto struct {
	Name        *string `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description *string `json:"description,omitempty" nullable:"true"`
	Domain      *string `json:"domain,omitempty" nullable:"true" maxLength:"255"`
}

func (in CompanyDto) ToModel(id uuid.UUID) models.Company {
	return models.Company{
		UUID:        id,
		Name:        in.Name,
		Description: in.Description,
		Domain:      in.Domain,
	}
}
