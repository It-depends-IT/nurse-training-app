package dto

import (
	"backend/shared/models"
	"backend/shared/models/enums"

	"github.com/google/uuid"
)

type GetTheoriesParams struct {
	ModuleUUID uuid.UUID           `query:"module_uuid" doc:"Only theories of this module"`
	Status     enums.ContentStatus `query:"status" doc:"Only theories with this status. Without it, every theory except the ARCHIVED ones is returned."`
}

type TheoryDto struct {
	ModuleUUID         uuid.UUID           `json:"module_uuid"`
	Name               *string             `json:"name,omitempty" nullable:"true" maxLength:"255"`
	Description        *string             `json:"description,omitempty" nullable:"true"`
	EstimatedStudyTime *int32              `json:"estimated_study_time,omitempty" nullable:"true" minimum:"0"`
	SortIndex          int32               `json:"sort_index"`
	Status             enums.ContentStatus `json:"status,omitempty" enum:"PUBLISHED,CONCEPT" doc:"Defaults to CONCEPT when creating, and to the current status when updating. Deleting archives."`
}

func (in TheoryDto) ToModel(id uuid.UUID) models.Theory {
	return models.Theory{
		UUID:               id,
		ModuleUUID:         in.ModuleUUID,
		Name:               in.Name,
		Description:        in.Description,
		EstimatedStudyTime: in.EstimatedStudyTime,
		SortIndex:          in.SortIndex,
		Status:             in.Status,
	}
}
