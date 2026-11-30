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
	// Below RabbitMQ's consumer_timeout (30 minutes by default), after which it closes the channel.
	maxHold = 10 * time.Minute
)

// dependencies reports whether the circuit breakers of everything a handler calls are closed.
type dependencies interface {
	Ready() bool
	WaitUntilReady(ctx context.Context) error
}

// holdWhileDown runs fn, and while one of its dependencies is down (its breaker is open) holds the message
// and tries again once it recovers, for up to maxHold. Failing the message instead would use up its
// deliveries during an outage and dead-letter it.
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
