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

type EmailVerificationConsumer struct {
	Service *services.EmailVerificationService
	Logger  *slog.Logger
}

func NewEmailVerificationConsumer(service *services.EmailVerificationService, logger *slog.Logger) *EmailVerificationConsumer {
	return &EmailVerificationConsumer{
		Service: service,
		Logger:  logger,
	}
}

func (consumer *EmailVerificationConsumer) HandleEmailVerification(ctx context.Context, delivery amqp.Delivery) {
	var message queue.EmailVerificationMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil || message.EmailVerificationUUID == uuid.Nil {
		consumer.Logger.Error("invalid email verification message, dead-lettering it", "error", err, "message_id", delivery.MessageId)
		_ = delivery.Reject(false)
		return
	}

	logger := consumer.Logger.With("email_verification_uuid", message.EmailVerificationUUID)

	sent, err := holdWhileDown(ctx, consumer.Service, logger, func(ctx context.Context) (bool, error) {
		return consumer.Service.SendEmailVerification(ctx, message.EmailVerificationUUID)
	})
	switch {
	case ctx.Err() != nil:
		_ = delivery.Nack(false, true)
		return
	case errors.Is(err, services.ErrEmailVerificationNotFound):
		logger.Warn("email verification no longer exists, dropping message")
	case errors.Is(err, services.ErrEmailVerificationExpired):
		logger.Warn("email verification has expired or was used, dropping message")
	case errors.Is(err, mailer.ErrPermanent):
		logger.Error("email verification can never be delivered, dead-lettering it", "error", err)
		_ = delivery.Reject(false)
		return
	case err != nil:
		logger.Error("failed to send email verification, retrying",
			"error", err, "delivery_count", delivery.Headers["x-delivery-count"], "delay", retryDelay)
		requeue(ctx, delivery)
		return
	case sent:
		logger.Info("email verification sent")
	default:
		logger.Info("email verification was already sent, skipping")
	}

	_ = delivery.Ack(false)
}
