package consumers

import (
	"backend/queue-worker/mailer"
	"context"
	"errors"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	retryDelay = 10 * time.Second
	maxHold    = 10 * time.Minute
)

type dependencies interface {
	Ready() bool
	WaitUntilReady(ctx context.Context) error
}

func holdWhileDown(ctx context.Context, deps dependencies, logger *slog.Logger, fn func(ctx context.Context) (bool, error)) (bool, error) {
	holdUntil := time.Now().Add(maxHold)

	for {
		if err := deps.WaitUntilReady(ctx); err != nil {
			return false, err
		}

		done, err := fn(ctx)
		if err == nil || errors.Is(err, mailer.ErrPermanent) || deps.Ready() || time.Now().After(holdUntil) {
			return done, err
		}

		logger.Warn("a dependency is down, holding the message until it recovers", "error", err)
	}
}

func requeue(ctx context.Context, delivery amqp.Delivery) {
	select {
	case <-ctx.Done():
	case <-time.After(retryDelay):
	}

	_ = delivery.Nack(false, true)
}
