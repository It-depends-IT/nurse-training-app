package dto

import "github.com/google/uuid"

type RoleIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	RoleID    uuid.UUID `path:"roleId" doc:"Role UUID"`
}
