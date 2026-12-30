package queue

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	CertificateQueue           = "certificates"
	CertificateDeadLetterQueue = "certificates.dead"

	PasswordResetQueue           = "password-resets"
	PasswordResetDeadLetterQueue = "password-resets.dead"

	EmailVerificationQueue           = "email-verifications"
	EmailVerificationDeadLetterQueue = "email-verifications.dead"

	CourseReminderQueue           = "course-reminders"
	CourseReminderDeadLetterQueue = "course-reminders.dead"

	deliveryLimit = 5
)

const (
	dialTimeout  = 5 * time.Second
	closeTimeout = time.Second
)

func dial(ctx context.Context, url string) (*amqp.Connection, error) {
	deadline := time.Now().Add(dialTimeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}

	return amqp.DialConfig(url, amqp.Config{
		Heartbeat: 10 * time.Second,
		Locale:    "en_US",
		Dial: func(network, addr string) (net.Conn, error) {
			dialer := net.Dialer{Deadline: deadline}
			conn, err := dialer.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			if err := conn.SetDeadline(deadline); err != nil {
				_ = conn.Close()
				return nil, err
			}
			return conn, nil
		},
	})
}

func closeConn(conn *amqp.Connection) {
	_ = conn.CloseDeadline(time.Now().Add(closeTimeout))
}

type CertificateMessage struct {
	CertificateUUID uuid.UUID `json:"certificate_uuid"`
	UserUUID        uuid.UUID `json:"user_uuid"`
	ModuleUUID      uuid.UUID `json:"module_uuid"`
}

type PasswordResetMessage struct {
	PasswordResetUUID uuid.UUID `json:"password_reset_uuid"`
}

type EmailVerificationMessage struct {
	EmailVerificationUUID uuid.UUID `json:"email_verification_uuid"`
}

type CourseReminderMessage struct {
	CourseReminderUUID uuid.UUID `json:"course_reminder_uuid"`
}

func declare(ch *amqp.Channel) error {
	if err := declareQueue(ch, CertificateQueue, CertificateDeadLetterQueue); err != nil {
		return err
	}

	if err := declareQueue(ch, PasswordResetQueue, PasswordResetDeadLetterQueue); err != nil {
		return err
	}

	if err := declareQueue(ch, EmailVerificationQueue, EmailVerificationDeadLetterQueue); err != nil {
		return err
	}

	return declareQueue(ch, CourseReminderQueue, CourseReminderDeadLetterQueue)
}

func declareQueue(ch *amqp.Channel, queue string, deadLetterQueue string) error {
	if _, err := ch.QueueDeclare(deadLetterQueue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg: amqp.QueueTypeQuorum,
	}); err != nil {
		return fmt.Errorf("declare %s: %w", deadLetterQueue, err)
	}

	if _, err := ch.QueueDeclare(queue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg:           amqp.QueueTypeQuorum,
		"x-delivery-limit":          deliveryLimit,
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": deadLetterQueue,
	}); err != nil {
		return fmt.Errorf("declare %s: %w", queue, err)
	}

	return nil
}
