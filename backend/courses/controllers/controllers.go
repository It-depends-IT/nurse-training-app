package controllers

import (
	"backend/courses/services"
	"backend/shared/httpapi"
	"backend/shared/resilience"
	"context"
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Output[T any] struct {
	Body T
}

func output[T any](body T) *Output[T] {
	return &Output[T]{Body: body}
}

func currentUserID(ctx context.Context) (uuid.UUID, error) {
	auth, ok := httpapi.CurrentAuth(ctx)
	if !ok {
		return uuid.Nil, huma.Error401Unauthorized("not authenticated")
	}
	return auth.User.UUID, nil
}

func apiError(err error, resource string) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return huma.Error404NotFound(resource + " not found")
	case errors.Is(err, services.ErrCaseNotStarted),
		errors.Is(err, services.ErrCaseCompleted),
		errors.Is(err, services.ErrCaseFailed),
		errors.Is(err, services.ErrCaseHasNoQuestions),
		errors.Is(err, services.ErrNotCurrentQuestion),
		errors.Is(err, services.ErrCertificatePending):
		return huma.Error409Conflict(err.Error())
	case errors.Is(err, services.ErrOptionNotFound),
		errors.Is(err, services.ErrNoOptionChosen),
		errors.Is(err, services.ErrSingleOptionOnly):
		return huma.Error422UnprocessableEntity(err.Error())
	case errors.Is(err, resilience.ErrUnavailable),
		errors.Is(err, resilience.ErrTimeout),
		errors.Is(err, context.DeadlineExceeded):
		return huma.Error503ServiceUnavailable("a dependency is temporarily unavailable, try again later")
	default:
		return huma.Error500InternalServerError("internal server error")
	}
}
