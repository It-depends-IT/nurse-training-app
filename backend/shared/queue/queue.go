package queue

import (
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	CertificateQueue           = "certificates"
	CertificateDeadLetterQueue = "certificates.dead"

	certificateDeliveryLimit = 5
)

type CertificateMessage struct {
	CertificateUUID uuid.UUID `json:"certificate_uuid"`
	UserUUID        uuid.UUID `json:"user_uuid"`
	ModuleUUID      uuid.UUID `json:"module_uuid"`
}

func declare(ch *amqp.Channel) error {
	if _, err := ch.QueueDeclare(CertificateDeadLetterQueue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg: amqp.QueueTypeQuorum,
	}); err != nil {
		return fmt.Errorf("declare %s: %w", CertificateDeadLetterQueue, err)
	}

	if _, err := ch.QueueDeclare(CertificateQueue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg:           amqp.QueueTypeQuorum,
		"x-delivery-limit":          certificateDeliveryLimit,
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": CertificateDeadLetterQueue,
	}); err != nil {
		return fmt.Errorf("declare %s: %w", CertificateQueue, err)
	}

	return nil
}
