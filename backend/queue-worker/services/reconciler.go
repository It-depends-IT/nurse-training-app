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

// Outbox is a table whose rows must each end up as a message on the queue. The row is the source of truth and
// its queued_at column records when the broker last accepted its message, so the reconciler can re-queue rows
// whose message was never published or was lost (dead-lettered) after publishing.
type Outbox[T any] interface {
	// Pending returns rows that are unsent and were never queued, or were queued long enough ago to assume the message was lost.
	Pending(ctx context.Context, now time.Time, limit int) ([]T, error)
	// Claim sets queued_at to now if no one else changed it since Pending, so replicas don't queue a row twice.
	Claim(ctx context.Context, item T, now time.Time) (bool, error)
	// Release restores queued_at after a failed publish, so the row is picked up again by the next sweep.
	Release(ctx context.Context, item T, claimedAt time.Time) error
	Publish(ctx context.Context, item T) error
	ID(item T) string
}

type sweeper struct {
	name  string
	sweep func(ctx context.Context, now time.Time) (int, error)
}

// Reconciler periodically re-queues what was lost between an outbox table and RabbitMQ.
type Reconciler struct {
	Logger   *slog.Logger
	sweepers []sweeper
}

func NewReconciler(logger *slog.Logger) *Reconciler {
	return &Reconciler{Logger: logger.With("component", "reconciler")}
}

// Watch adds an outbox to the reconciler. Call it before Run.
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
