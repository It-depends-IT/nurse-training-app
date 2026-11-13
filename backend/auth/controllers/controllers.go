package controllers

import (
	"backend/auth/services"
	"backend/shared/authtoken"
	"backend/shared/httpapi"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type BodyInput[T any] struct {
	Body T
}

type Output[T any] struct {
	Body T
}

func output[T any](body T) *Output[T] {
	return &Output[T]{Body: body}
}

// currentAuth returns the authenticated user. It must only be used in
// operations protected by httpapi.RequireAuth.
func currentAuth(ctx context.Context) authtoken.Auth {
	auth, _ := httpapi.CurrentAuth(ctx)
	return auth
}

// authError maps service errors to problem+json responses. Unexpected errors
// are returned without details.
func authError(err error) error {
	switch {
	case errors.Is(err, services.ErrInvalidCredentials),
		errors.Is(err, services.ErrInvalidTOTP),
		errors.Is(err, services.ErrInvalidChallenge):
		return huma.Error401Unauthorized(err.Error())
	case errors.Is(err, services.ErrInactiveUser):
		return huma.Error403Forbidden(err.Error())
	case errors.Is(err, services.ErrTOTPEnabled),
		errors.Is(err, services.ErrTOTPNotEnabled),
		errors.Is(err, services.ErrTOTPNotSetUp):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, services.ErrUnknownCompany):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return huma.Error409Conflict("an account with this email already exists")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
