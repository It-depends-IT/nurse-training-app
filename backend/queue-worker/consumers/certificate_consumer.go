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

type CertificateConsumer struct {
	Service *services.CertificateService
	Logger  *slog.Logger
}

func NewCertificateConsumer(service *services.CertificateService, logger *slog.Logger) *CertificateConsumer {
	return &CertificateConsumer{
		Service: service,
		Logger:  logger,
	}
}

func (consumer *CertificateConsumer) HandleCertificate(ctx context.Context, delivery amqp.Delivery) {
	var message queue.CertificateMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil || message.CertificateUUID == uuid.Nil {
		consumer.Logger.Error("invalid certificate message, dead-lettering it", "error", err, "message_id", delivery.MessageId)
		_ = delivery.Reject(false)
		return
	}

	logger := consumer.Logger.With("certificate_uuid", message.CertificateUUID)

	sent, err := holdWhileDown(ctx, consumer.Service, logger, func(ctx context.Context) (bool, error) {
		return consumer.Service.SendCertificate(ctx, message.CertificateUUID)
	})
	switch {
	case ctx.Err() != nil:
		_ = delivery.Nack(false, true) // shutting down, leave it for the next worker
		return
	case errors.Is(err, services.ErrCertificateNotFound):
		logger.Warn("certificate no longer exists, dropping message")
	case errors.Is(err, mailer.ErrPermanent):
		logger.Error("certificate can never be delivered, dead-lettering it", "error", err)
		_ = delivery.Reject(false)
		return
	case err != nil:
		logger.Error("failed to send certificate, retrying",
			"error", err, "delivery_count", delivery.Headers["x-delivery-count"], "delay", retryDelay)
		requeue(ctx, delivery)
		return
	case sent:
		logger.Info("certificate sent")
	default:
		logger.Info("certificate was already sent, skipping")
	}

	_ = delivery.Ack(false)
}
