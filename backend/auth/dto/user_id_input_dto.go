package dto

import "github.com/google/uuid"

type UserIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
	UserID    uuid.UUID `path:"userId" doc:"User UUID"`
}
