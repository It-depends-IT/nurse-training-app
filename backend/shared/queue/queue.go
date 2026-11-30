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

	certificateDeliveryLimit = 5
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
