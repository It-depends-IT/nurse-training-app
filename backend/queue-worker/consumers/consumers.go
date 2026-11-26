package consumers

import (
	"context"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const retryDelay = 10 * time.Second

func requeue(ctx context.Context, delivery amqp.Delivery) {
	select {
	case <-ctx.Done():
	case <-time.After(retryDelay):
	}

	_ = delivery.Nack(false, true)
}
