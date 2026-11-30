package queue

import (
	"backend/shared/resilience"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const reconnectTimeout = 10 * time.Minute

type Handler func(ctx context.Context, delivery amqp.Delivery)

func Consume(ctx context.Context, url string, queue string, handle Handler, logger *slog.Logger) {
	logger = logger.With("queue", queue)

	for ctx.Err() == nil {
		var conn *amqp.Connection
		var deliveries <-chan amqp.Delivery

		err := resilience.RetryStartup(ctx, logger, "rabbitmq", reconnectTimeout, func(context.Context) error {
			var err error
			conn, deliveries, err = subscribe(ctx, url, queue)
			return err
		})
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			logger.Error("could not reach rabbitmq, still retrying", "error", err)
			continue
		}

		logger.Info("consuming queue")
		err = deliver(ctx, deliveries, handle, logger)
		closeConn(conn)

		if ctx.Err() == nil {
			logger.Warn("consumer disconnected, reconnecting", "error", err)
		}
	}
}

func subscribe(ctx context.Context, url string, queue string) (*amqp.Connection, <-chan amqp.Delivery, error) {
	conn, err := dial(ctx, url)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}

	deliveries, err := func() (<-chan amqp.Delivery, error) {
		ch, err := conn.Channel()
		if err != nil {
			return nil, fmt.Errorf("open rabbitmq channel: %w", err)
		}
		if err := declare(ch); err != nil {
			return nil, err
		}
		if err := ch.Qos(1, 0, false); err != nil {
			return nil, fmt.Errorf("set prefetch: %w", err)
		}
		deliveries, err := ch.ConsumeWithContext(ctx, queue, "", false, false, false, false, nil)
		if err != nil {
			return nil, fmt.Errorf("consume %s: %w", queue, err)
		}
		return deliveries, nil
	}()
	if err != nil {
		closeConn(conn)
		return nil, nil, err
	}

	return conn, deliveries, nil
}

func deliver(ctx context.Context, deliveries <-chan amqp.Delivery, handle Handler, logger *slog.Logger) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case delivery, ok := <-deliveries:
			if !ok {
				return errors.New("delivery channel closed")
			}
			handleSafely(ctx, delivery, handle, logger)
		}
	}
}

func handleSafely(ctx context.Context, delivery amqp.Delivery, handle Handler, logger *slog.Logger) {
	defer func() {
		if recovered := recover(); recovered != nil {
			logger.Error("message handler panicked, requeueing message",
				"panic", recovered, "message_id", delivery.MessageId, "stack", string(debug.Stack()))
			_ = delivery.Nack(false, true)
		}
	}()

	handle(ctx, delivery)
}
