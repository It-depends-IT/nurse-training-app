package dto

import "github.com/google/uuid"

type PostRoleInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	Body      RoleDto
}
