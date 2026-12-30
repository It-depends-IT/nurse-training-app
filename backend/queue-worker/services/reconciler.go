package services

import (
	"backend/shared/resilience"
	"context"
	"errors"
	"log/slog"
	"time"
)

const (
	reconcileInterval = time.Minute
	reconcileBatch    = 100
)

type Outbox[T any] interface {
	Pending(ctx context.Context, now time.Time, limit int) ([]T, error)
	Claim(ctx context.Context, item T, now time.Time) (bool, error)
	Release(ctx context.Context, item T, claimedAt time.Time) error
	Publish(ctx context.Context, item T) error
	ID(item T) string
}

type sweeper struct {
	name  string
	sweep func(ctx context.Context, now time.Time) (int, error)
}

type Reconciler struct {
	Logger   *slog.Logger
	sweepers []sweeper
}

func NewReconciler(logger *slog.Logger) *Reconciler {
	return &Reconciler{Logger: logger.With("component", "reconciler")}
}

func Watch[T any](r *Reconciler, name string, outbox Outbox[T]) {
	logger := r.Logger.With("outbox", name)
	r.sweepers = append(r.sweepers, sweeper{
		name: name,
		sweep: func(ctx context.Context, now time.Time) (int, error) {
			return sweep(ctx, outbox, now, logger)
		},
	})
}

func (r *Reconciler) Run(ctx context.Context) {
	ticker := time.NewTicker(reconcileInterval)
	defer ticker.Stop()

	for {
		for _, s := range r.sweepers {
			queued, err := s.sweep(ctx, time.Now().UTC().Truncate(time.Microsecond))
			if err != nil && ctx.Err() == nil {
				r.Logger.Warn("reconciling failed, retrying next sweep", "outbox", s.name, "error", err, "queued", queued)
			} else if queued > 0 {
				r.Logger.Info("queued pending messages", "outbox", s.name, "count", queued)
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func sweep[T any](ctx context.Context, outbox Outbox[T], now time.Time, logger *slog.Logger) (int, error) {
	items, err := outbox.Pending(ctx, now, reconcileBatch)
	if err != nil {
		return 0, err
	}

	return publish(ctx, outbox, items, now, logger)
}

func publish[T any](ctx context.Context, outbox Outbox[T], items []T, now time.Time, logger *slog.Logger) (int, error) {
	queued := 0
	for _, item := range items {
		claimed, err := outbox.Claim(ctx, item, now)
		if err != nil {
			return queued, err
		}
		if !claimed {
			continue
		}

		err = outbox.Publish(ctx, item)
		if err != nil {
			if releaseErr := outbox.Release(ctx, item, now); releaseErr != nil {
				err = errors.Join(err, releaseErr)
			}
			if errors.Is(err, resilience.ErrUnavailable) {
				return queued, err
			}
			logger.Warn("failed to queue message", "id", outbox.ID(item), "error", err)
			continue
		}

		queued++
	}

	return queued, nil
}
