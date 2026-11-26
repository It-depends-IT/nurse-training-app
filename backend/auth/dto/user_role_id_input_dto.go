package dto

import "github.com/google/uuid"

type UserRoleIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	UserID    uuid.UUID `path:"userId" doc:"User UUID"`
	RoleID    uuid.UUID `path:"roleId" doc:"Role UUID"`
}
