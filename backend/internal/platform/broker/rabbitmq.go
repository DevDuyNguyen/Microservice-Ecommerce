// Package broker holds RabbitMQ plumbing shared by the inbound (consumer)
// and outbound (publisher) adapters: connection and topology.
//
// Topology (per channel, shown for email):
//
//	exchange "notifications" (direct) ──"email"──> queue notifications.email  <── worker consumes
//	                                                        ^
//	                         dead-letter on TTL expiry      │
//	queue notifications.email.retry.5s  (x-message-ttl=5s) ─┘   <── worker publishes failed jobs here
//	queue notifications.dlq                                      <── worker publishes given-up jobs here
//
// The retry delay is part of the retry queue name, so changing RETRY_DELAY
// declares a new queue instead of failing with PRECONDITION_FAILED
// (queue arguments cannot be changed after creation).
package broker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"notification-service/internal/core/domain"
)

const (
	ExchangeMain = "notifications"
	QueueDLQ     = "notifications.dlq"
)

// QueueFor returns the work queue for a channel, e.g. "notifications.email".
func QueueFor(c domain.Channel) string { return "notifications." + string(c) }

// RetryQueueFor returns the delay queue for a channel, e.g. "notifications.email.retry.5s".
func RetryQueueFor(c domain.Channel, delay time.Duration) string {
	return fmt.Sprintf("%s.retry.%s", QueueFor(c), delay)
}

// Message is the payload put on the queues. Only the ID travels; the worker
// reads the latest state from the database.
type Message struct {
	ID string `json:"id"`
}

// Dial connects to RabbitMQ, retrying while the broker is starting up.
func Dial(ctx context.Context, url string, log *slog.Logger) (*amqp.Connection, error) {
	const attempts = 10
	var lastErr error
	for i := 1; i <= attempts; i++ {
		conn, err := amqp.Dial(url)
		if err == nil {
			return conn, nil
		}
		lastErr = err
		log.Warn("rabbitmq not ready, retrying", "attempt", i, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("connect rabbitmq: %w", lastErr)
}

// DeclareTopology creates exchanges and queues. It is idempotent, so both the
// API and the worker call it on startup.
func DeclareTopology(conn *amqp.Connection, channels []domain.Channel, retryDelay time.Duration) error {
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(ExchangeMain, amqp.ExchangeDirect, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare exchange %s: %w", ExchangeMain, err)
	}
	if _, err := ch.QueueDeclare(QueueDLQ, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %s: %w", QueueDLQ, err)
	}

	for _, c := range channels {
		work := QueueFor(c)
		if _, err := ch.QueueDeclare(work, true, false, false, false, nil); err != nil {
			return fmt.Errorf("declare queue %s: %w", work, err)
		}
		if err := ch.QueueBind(work, string(c), ExchangeMain, false, nil); err != nil {
			return fmt.Errorf("bind queue %s: %w", work, err)
		}

		retry := RetryQueueFor(c, retryDelay)
		if _, err := ch.QueueDeclare(retry, true, false, false, false, amqp.Table{
			"x-message-ttl":             retryDelay.Milliseconds(),
			"x-dead-letter-exchange":    "",   // default exchange routes by queue name...
			"x-dead-letter-routing-key": work, // ...straight back to the work queue
		}); err != nil {
			return fmt.Errorf("declare queue %s: %w", retry, err)
		}
	}
	return nil
}
