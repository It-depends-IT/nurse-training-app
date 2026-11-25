package consumers

import (
	"backend/queue_worker/services"
	"backend/shared/queue"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const retryDelay = 10 * time.Second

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

	sent, err := consumer.Service.SendCertificate(ctx, message.CertificateUUID)
	switch {
	case errors.Is(err, services.ErrCertificateNotFound):
		logger.Warn("certificate no longer exists, dropping message")
	case err != nil:
		logger.Error("failed to send certificate, retrying",
			"error", err, "delivery_count", delivery.Headers["x-delivery-count"], "delay", retryDelay)

		select {
		case <-ctx.Done():
		case <-time.After(retryDelay):
		}

		_ = delivery.Nack(false, true)
		return
	case sent:
		logger.Info("certificate sent")
	default:
		logger.Info("certificate was already sent, skipping")
	}

	_ = delivery.Ack(false)
}
