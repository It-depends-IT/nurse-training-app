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

type CourseReminderConsumer struct {
	Service *services.CourseReminderService
	Logger  *slog.Logger
}

func NewCourseReminderConsumer(service *services.CourseReminderService, logger *slog.Logger) *CourseReminderConsumer {
	return &CourseReminderConsumer{
		Service: service,
		Logger:  logger,
	}
}

func (consumer *CourseReminderConsumer) HandleCourseReminder(ctx context.Context, delivery amqp.Delivery) {
	var message queue.CourseReminderMessage
	if err := json.Unmarshal(delivery.Body, &message); err != nil || message.CourseReminderUUID == uuid.Nil {
		consumer.Logger.Error("invalid course reminder message, dead-lettering it", "error", err, "message_id", delivery.MessageId)
		_ = delivery.Reject(false)
		return
	}

	logger := consumer.Logger.With("course_reminder_uuid", message.CourseReminderUUID)

	sent, err := holdWhileDown(ctx, consumer.Service, logger, func(ctx context.Context) (bool, error) {
		return consumer.Service.SendCourseReminder(ctx, message.CourseReminderUUID)
	})
	switch {
	case ctx.Err() != nil:
		_ = delivery.Nack(false, true)
		return
	case errors.Is(err, services.ErrCourseReminderNotFound):
		logger.Warn("course reminder no longer exists, dropping message")
	case errors.Is(err, services.ErrCourseReminderCancelled):
		logger.Info("course reminder is no longer needed, cancelled it")
	case errors.Is(err, mailer.ErrPermanent):
		logger.Error("course reminder can never be delivered, dead-lettering it", "error", err)
		_ = delivery.Reject(false)
		return
	case err != nil:
		logger.Error("failed to send course reminder, retrying",
			"error", err, "delivery_count", delivery.Headers["x-delivery-count"], "delay", retryDelay)
		requeue(ctx, delivery)
		return
	case sent:
		logger.Info("course reminder sent")
	default:
		logger.Info("course reminder was already sent, skipping")
	}

	_ = delivery.Ack(false)
}
