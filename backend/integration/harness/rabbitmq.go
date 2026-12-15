package harness

import (
	"context"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

func (e *Env) Publish(t testing.TB, queue string, body []byte) {
	t.Helper()
	conn, ch := e.rabbit(t)
	defer conn.Close()
	defer ch.Close()

	if err := ch.Confirm(false); err != nil {
		t.Fatalf("enable publisher confirms: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	confirmation, err := ch.PublishWithDeferredConfirmWithContext(ctx, "", queue, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
	if err != nil {
		t.Fatalf("publish to %s: %v", queue, err)
	}
	if ok, err := confirmation.WaitContext(ctx); err != nil || !ok {
		t.Fatalf("publish to %s not confirmed: %v", queue, err)
	}
}

func (e *Env) TakeDeadLetter(t testing.TB, queue string, body []byte, timeout time.Duration) {
	t.Helper()
	conn, ch := e.rabbit(t)
	defer conn.Close()
	defer ch.Close()

	Eventually(t, timeout, "dead letter in "+queue, func() error {
		var others []amqp.Delivery
		defer func() {
			for _, other := range others {
				_ = other.Nack(false, true)
			}
		}()
		for {
			delivery, ok, err := ch.Get(queue, false)
			if err != nil {
				t.Fatalf("get from %s: %v", queue, err)
			}
			if !ok {
				return errNotYet
			}
			if string(delivery.Body) == string(body) {
				_ = delivery.Ack(false)
				return nil
			}
			others = append(others, delivery)
		}
	})
}

func (e *Env) HasMessage(t testing.TB, queue string, body []byte) bool {
	t.Helper()
	conn, ch := e.rabbit(t)
	defer conn.Close()
	defer ch.Close()

	var seen []amqp.Delivery
	defer func() {
		for _, delivery := range seen {
			_ = delivery.Nack(false, true)
		}
	}()
	for {
		delivery, ok, err := ch.Get(queue, false)
		if err != nil {
			t.Fatalf("get from %s: %v", queue, err)
		}
		if !ok {
			return false
		}
		seen = append(seen, delivery)
		if string(delivery.Body) == string(body) {
			return true
		}
	}
}

func (e *Env) QueueDepth(t testing.TB, queue string) int {
	t.Helper()
	conn, ch := e.rabbit(t)
	defer conn.Close()
	defer ch.Close()

	q, err := ch.QueueDeclarePassive(queue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg: amqp.QueueTypeQuorum,
	})
	if err != nil {
		t.Fatalf("inspect %s: %v", queue, err)
	}
	return q.Messages
}

func (e *Env) rabbit(t testing.TB) (*amqp.Connection, *amqp.Channel) {
	t.Helper()
	conn, err := amqp.Dial(e.RabbitMQURL)
	if err != nil {
		t.Fatalf("connect to rabbitmq at %s: %v", e.RabbitMQURL, err)
	}
	ch, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		t.Fatalf("open rabbitmq channel: %v", err)
	}
	return conn, ch
}

type notYet struct{}

func (notYet) Error() string { return "not there yet" }

var errNotYet error = notYet{}
