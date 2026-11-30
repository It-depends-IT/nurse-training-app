package consumers

import (
	"backend/queue-worker/mailer"
	"backend/queue-worker/services"
	"backend/shared/queue"
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type PasswordResetConsumer struct {
	Service *services.PasswordResetService
	Logger  *slog.Logger
}

func NewPasswordResetConsumer(service *services.PasswordResetService, logger *slog.Logger) *PasswordResetConsumer {
	return &PasswordResetConsumer{
		Service: service,
		Logger:  logger,
	}
}

func (consumer *PasswordResetConsumer) HandlePasswordReset(ctx context.Context, delivery amqp.Delivery) {
	var message queue.PasswordResetMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil || message.PasswordResetUUID == uuid.Nil {
		consumer.Logger.Error("invalid password reset message, dead-lettering it", "error", err, "message_id", delivery.MessageId)
		_ = delivery.Reject(false)
		return
	}

	logger := consumer.Logger.With("password_reset_uuid", message.PasswordResetUUID)

	sent, err := holdWhileDown(ctx, consumer.Service, logger, func(ctx context.Context) (bool, error) {
		return consumer.Service.SendPasswordReset(ctx, message.PasswordResetUUID)
	})
	switch {
	case ctx.Err() != nil:
		_ = delivery.Nack(false, true) // shutting down, leave it for the next worker
		return
	case errors.Is(err, services.ErrPasswordResetNotFound):
		logger.Warn("password reset no longer exists, dropping message")
	case errors.Is(err, services.ErrPasswordResetExpired):
		logger.Warn("password reset has expired or was used, dropping message")
	case errors.Is(err, mailer.ErrPermanent):
		logger.Error("password reset can never be delivered, dead-lettering it", "error", err)
		_ = delivery.Reject(false)
		return
	case err != nil:
		logger.Error("failed to send password reset, retrying",
			"error", err, "delivery_count", delivery.Headers["x-delivery-count"], "delay", retryDelay)
		requeue(ctx, delivery)
		return
	case sent:
		logger.Info("password reset sent")
	default:
		logger.Info("password reset was already sent, skipping")
	}

	_ = delivery.Ack(false)
}
