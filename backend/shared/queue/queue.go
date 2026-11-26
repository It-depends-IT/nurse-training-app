package queue

import (
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	CertificateQueue           = "certificates"
	CertificateDeadLetterQueue = "certificates.dead"

	PasswordResetQueue           = "password-resets"
	PasswordResetDeadLetterQueue = "password-resets.dead"

	deliveryLimit = 5
)

type CertificateMessage struct {
	CertificateUUID uuid.UUID `json:"certificate_uuid"`
	UserUUID        uuid.UUID `json:"user_uuid"`
	ModuleUUID      uuid.UUID `json:"module_uuid"`
}

type PasswordResetMessage struct {
	PasswordResetUUID uuid.UUID `json:"password_reset_uuid"`
}

func declare(ch *amqp.Channel) error {
	if err := declareQueue(ch, CertificateQueue, CertificateDeadLetterQueue); err != nil {
		return err
	}

	return declareQueue(ch, PasswordResetQueue, PasswordResetDeadLetterQueue)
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
