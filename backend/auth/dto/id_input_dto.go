package dto

import "github.com/google/uuid"

type IDInput struct {
	ID uuid.UUID `path:"id" doc:"Resource UUID"`
}
