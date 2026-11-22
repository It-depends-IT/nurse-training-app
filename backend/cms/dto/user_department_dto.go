package dto

import (
	"backend/shared/models"
	"github.com/google/uuid"
)

type UserDepartmentKey struct {
	UserID       uuid.UUID `path:"userId" doc:"User UUID"`
	DepartmentID uuid.UUID `path:"departmentId" doc:"Company department UUID"`
}

type UserDepartmentInput struct {
	UserUUID       uuid.UUID `json:"user_uuid"`
	DepartmentUUID uuid.UUID `json:"department_uuid"`
}

type UserDepartmentDto struct {
	UserID         uuid.UUID `json:"user_id"`
	DepartmentUUID uuid.UUID `json:"department_uuid"`
}

func (in UserDepartmentDto) ToModel(id uuid.UUID) models.UserDepartment {
	return models.UserDepartment{
		UUID:           id,
		UserID:         in.UserID,
		DepartmentUUID: in.DepartmentUUID,
	}
}
