package services

import (
	"backend/shared/resilience"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

var databasePolicy = resilience.Options{
	Timeout:          15 * time.Second,
	MaxRetries:       3,
	Backoff:          500 * time.Millisecond,
	MaxBackoff:       5 * time.Second,
	FailureThreshold: 5,
	OpenDelay:        15 * time.Second,
	IsFailure:        func(err error) bool { return !errors.Is(err, gorm.ErrRecordNotFound) },
}

// NewDatabaseGuard guards the worker's database calls. Every service gets the same guard, so they share one breaker.
func NewDatabaseGuard(logger *slog.Logger) *resilience.Guard {
	return resilience.NewGuard("database", logger, databasePolicy)
}
