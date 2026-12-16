package controllers

import (
	"backend/cms/services"
	"backend/shared/httpapi"
	"backend/shared/rbac"
	"backend/shared/resilience"
	"backend/shared/storage"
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
	case errors.Is(err, services.ErrDomainTaken),
		errors.Is(err, services.ErrEmailTaken):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, services.ErrCompanyChange),
		errors.Is(err, services.ErrAssetCompanyChange),
		errors.Is(err, services.ErrBrandingCompanyChange),
		errors.Is(err, services.ErrLogoNotInCompany),
		errors.Is(err, services.ErrReminderSettingCompanyChange),
		errors.Is(err, services.ErrDepartmentNotInUserCompany),
		errors.Is(err, services.ErrStartQuestionNotInCase),
		errors.Is(err, services.ErrNextQuestionNotInCase),
		errors.Is(err, services.ErrCurrentQuestionNotInCase),
		errors.Is(err, services.ErrDuplicateUUID),
		errors.Is(err, services.ErrUnsupportedFileType),
		errors.Is(err, services.ErrEmptyFile):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, services.ErrFileTooLarge):
		return huma.Error413RequestEntityTooLarge(err.Error())
	case errors.Is(err, storage.ErrNotFound):
		return huma.Error404NotFound(resource + " file not found")
	case errors.Is(err, resilience.ErrUnavailable),
		errors.Is(err, resilience.ErrTimeout),
		errors.Is(err, context.DeadlineExceeded):
		return huma.Error503ServiceUnavailable("a dependency is temporarily unavailable, try again later")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
