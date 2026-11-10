package controllers

import (
	"errors"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

type Output[T any] struct {
	Body T
}

func output[T any](body T) *Output[T] {
	return &Output[T]{Body: body}
}

// dbError maps repository errors to problem+json responses. Unexpected errors
// are logged by gorm and returned without details.
func dbError(err error, resource string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return huma.Error404NotFound(resource + " not found")
	}
	return huma.Error500InternalServerError("internal server error")
}
