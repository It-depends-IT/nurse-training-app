package queue

import (
	"backend/shared/resilience"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

var publishPolicy = resilience.Options{
	Timeout:          2 * time.Second,
	MaxRetries:       2,
	Backoff:          100 * time.Millisecond,
	MaxBackoff:       500 * time.Millisecond,
	FailureThreshold: 3,
	OpenDelay:        15 * time.Second,
	IsFailure:        func(err error) bool { return !errors.Is(err, errNotAccepted) },
}

var errNotAccepted = errors.New("broker did not accept the message")

type Publisher struct {
	url   string
	guard *resilience.Guard

	lock chan struct{}
	conn *amqp.Connection
	ch   *amqp.Channel
}

func NewPublisher(url string, logger *slog.Logger) *Publisher {
	return &Publisher{
		url:   url,
		guard: resilience.NewGuard("rabbitmq", logger, publishPolicy),
		lock:  make(chan struct{}, 1),
	}
}

func (p *Publisher) acquire(ctx context.Context) error {
	select {
	case p.lock <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *Publisher) release() { <-p.lock }

func (p *Publisher) Connect(ctx context.Context) error {
	if err := p.acquire(ctx); err != nil {
		return err
	}
	defer p.release()

	_, err := p.channel(ctx)
	return err
}

func (p *Publisher) PublishCertificate(ctx context.Context, message CertificateMessage) error {
	return p.publishJSON(ctx, CertificateQueue, message.CertificateUUID.String(), message)
}

func (p *Publisher) PublishPasswordReset(ctx context.Context, message PasswordResetMessage) error {
	return p.publishJSON(ctx, PasswordResetQueue, message.PasswordResetUUID.String(), message)
}

func (p *Publisher) PublishEmailVerification(ctx context.Context, message EmailVerificationMessage) error {
	return p.publishJSON(ctx, EmailVerificationQueue, message.EmailVerificationUUID.String(), message)
}

func (p *Publisher) PublishCourseReminder(ctx context.Context, message CourseReminderMessage) error {
	return p.publishJSON(ctx, CourseReminderQueue, message.CourseReminderUUID.String(), message)
}

func (p *Publisher) publishJSON(ctx context.Context, queue string, messageId string, message any) error {
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("encode message: %w", err)
	}

	return p.guard.Run(ctx, func(ctx context.Context) error {
		return p.publish(ctx, queue, messageId, body)
	})
}

func (p *Publisher) publish(ctx context.Context, queue string, messageId string, body []byte) error {
	if err := p.acquire(ctx); err != nil {
		return err
	}
	defer p.release()

	ch, err := p.channel(ctx)
	if err != nil {
		return err
	}

	confirmation, err := ch.PublishWithDeferredConfirmWithContext(ctx, "", queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    messageId,
		Timestamp:    time.Now(),
		Body:         body,
	})
	if err != nil {
		p.reset()
		return fmt.Errorf("publish to %s: %w", queue, err)
	}

	acked, err := confirmation.WaitContext(ctx)
	if err != nil {
		p.reset()
		return fmt.Errorf("wait for confirmation from %s: %w", queue, err)
	}
	if !acked {
		return fmt.Errorf("publish to %s: %w", queue, errNotAccepted)
	}

	return nil
}

func (p *Publisher) channel(ctx context.Context) (*amqp.Channel, error) {
	if p.ch != nil && !p.ch.IsClosed() {
		return p.ch, nil
	}
	p.reset()

	conn, err := dial(ctx, p.url)
	if err != nil {
		return nil, fmt.Errorf("connect to rabbitmq: %w", err)
	}

	ch, err := conn.Channel()
	if err == nil {
		err = ch.Confirm(false)
	}
	if err == nil {
		err = declare(ch)
	}
	if err != nil {
		closeConn(conn)
		return nil, fmt.Errorf("open rabbitmq channel: %w", err)
	}

	p.conn = conn
	p.ch = ch
	return ch, nil
}

func (p *Publisher) reset() {
	if p.conn != nil {
		closeConn(p.conn)
	}
	p.conn = nil
	p.ch = nil
}

func (p *Publisher) Close() error {
	p.lock <- struct{}{}
	defer p.release()

	if p.conn == nil {
		return nil
	}
	err := p.conn.CloseDeadline(time.Now().Add(closeTimeout))
	p.conn = nil
	p.ch = nil
	if errors.Is(err, amqp.ErrClosed) {
		return nil
	}
	return err
}
