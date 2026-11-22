package dto

import (
	"backend/shared/models"

	"github.com/google/uuid"
)

type TermDto struct {
	CaseUUID    uuid.UUID `json:"case_uuid"`
	Term        *string   `json:"term,omitempty" nullable:"true" maxLength:"255"`
	Description *string   `json:"description,omitempty" nullable:"true"`
}

func (in TermDto) ToModel(id uuid.UUID) models.Term {
	return models.Term{
		UUID:        id,
		CaseUUID:    in.CaseUUID,
		Term:        in.Term,
		Description: in.Description,
	}
}
