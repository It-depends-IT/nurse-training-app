package controllers

import (
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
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

type Output[T any] struct {
	Body T
}

func output[T any](body T) *Output[T] {
	return &Output[T]{Body: body}
}

func currentAuth(ctx context.Context) authtoken.Auth {
	auth, _ := httpapi.CurrentAuth(ctx)
	return auth
}

func authError(err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidCredentials),
		errors.Is(err, services.ErrInvalidTOTP),
		errors.Is(err, services.ErrInvalidChallenge),
		errors.Is(err, services.ErrInvalidPasskey),
		errors.Is(err, services.ErrInvalidPasskeyToken):
		return huma.Error401Unauthorized(err.Error())
	case errors.Is(err, services.ErrInactiveUser):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, services.ErrTOTPEnabled),
		errors.Is(err, services.ErrTOTPNotEnabled),
		errors.Is(err, services.ErrTOTPNotSetUp),
		errors.Is(err, services.ErrTOTPHasPasskeys):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, services.ErrUnknownCompany):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return huma.Error409Conflict("an account with this email already exists")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}

func rbacError(err error, resource string) error {
	switch {
	case errors.Is(err, services.ErrForbidden),
		errors.Is(err, services.ErrPermissionEscalation),
		errors.Is(err, services.ErrSystemRole):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, services.ErrUserNotFound),
		errors.Is(err, services.ErrRoleNotFound):
		return huma.Error404NotFound(err.Error())
	case errors.Is(err, gorm.ErrRecordNotFound):
		return huma.Error404NotFound(resource + " not found")
	case errors.Is(err, services.ErrDuplicatePermission),
		errors.Is(err, services.ErrUnknownRole):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return huma.Error409Conflict(resource + " already exists")
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return huma.Error422UnprocessableEntity("a referenced resource does not exist")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
