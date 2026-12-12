package dto

import (
	"backend/shared/models"
	"github.com/google/uuid"
)

type GetUserDepartmentsParams struct {
	UserUUID       uuid.UUID `query:"user_uuid" doc:"Only memberships of this user"`
	DepartmentUUID uuid.UUID `query:"department_uuid" doc:"Only memberships of this department"`
}

type UserDepartmentKey struct {
	UserID       uuid.UUID `path:"userId" doc:"User UUID"`
	DepartmentID uuid.UUID `path:"departmentId" doc:"Company department UUID"`
}

type UserDepartmentInput struct {
	UserUUID       uuid.UUID `json:"user_uuid"`
	DepartmentUUID uuid.UUID `json:"department_uuid"`
}

func (in UserDepartmentInput) ToModel(id uuid.UUID) models.UserDepartment {
	return models.UserDepartment{
		UserUUID:       in.UserUUID,
		DepartmentUUID: in.DepartmentUUID,
	}
}

type UserDepartmentDto struct {
	UserID         uuid.UUID `json:"user_id"`
	DepartmentUUID uuid.UUID `json:"department_uuid"`
}

func (in UserDepartmentDto) ToModel(id uuid.UUID) models.UserDepartment {
	return models.UserDepartment{
		UserUUID:       in.UserID,
		DepartmentUUID: in.DepartmentUUID,
	}
}
