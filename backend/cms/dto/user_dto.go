package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type UserDto struct {
	NameFirst   *string          `json:"name_first,omitempty" nullable:"true" maxLength:"255"`
	NameLast    *string          `json:"name_last,omitempty" nullable:"true" maxLength:"255"`
	Email       string           `json:"email" format:"email" maxLength:"255"`
	Status      enums.UserStatus `json:"status"`
	CompanyUUID uuid.UUID        `json:"company_uuid"`
}

func (in UserDto) ToModel(id uuid.UUID) models.User {
	return models.User{
		UUID:        id,
		NameFirst:   in.NameFirst,
		NameLast:    in.NameLast,
		Email:       in.Email,
		Status:      in.Status,
		CompanyUUID: in.CompanyUUID,
	}
}
