package dto

import "github.com/google/uuid"

type CompanyIDInput struct {
	CompanyID uuid.UUID `path:"companyId" doc:"Company UUID"`
}
