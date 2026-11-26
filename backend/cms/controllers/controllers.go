package controllers

import (
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/rbac"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type IDInput struct {
	ID uuid.UUID `path:"id" doc:"Resource UUID"`
}

type BodyInput[T any] struct {
	Body T
}

type IDBodyInput[T any] struct {
	ID   uuid.UUID `path:"id" doc:"Resource UUID"`
	Body T
}

type Output[T any] struct {
	Body T
}

func output[T any](body T) *Output[T] {
	return &Output[T]{Body: body}
}

// permissions returns the permissions of the current user. Repositories use
// them to limit every query to the user's company.
func permissions(ctx context.Context) rbac.Permissions {
	auth, _ := httpapi.CurrentAuth(ctx)
	return auth.Permissions
}

// dbError maps repository errors to problem+json responses. Unexpected errors
// are logged by gorm and returned without details.
func dbError(err error, resource string) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return huma.Error404NotFound(resource + " not found")
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return huma.Error409Conflict(resource + " already exists")
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return huma.Error422UnprocessableEntity("a referenced resource does not exist")
	case errors.Is(err, services.ErrCompanyChange):
		return huma.Error422UnprocessableEntity(err.Error())
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
