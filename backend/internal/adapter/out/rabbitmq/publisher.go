// Package rabbitmq is the outbound adapter implementing out.EventPublisher.
package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/out"
	"notification-service/internal/platform/broker"
)

var _ out.EventPublisher = (*Publisher)(nil)

// Publisher publishes with publisher confirms, so a nil error means the
// broker has taken responsibility for the message.
type Publisher struct {
	mu sync.Mutex
	ch *amqp.Channel
}

func NewPublisher(conn *amqp.Connection) (*Publisher, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, fmt.Errorf("open channel: %w", err)
	}
	if err := ch.Confirm(false); err != nil {
		return nil, fmt.Errorf("enable confirms: %w", err)
	}
	return &Publisher{ch: ch}, nil
}

func (p *Publisher) PublishCreated(ctx context.Context, n *domain.Notification) error {
	body, err := json.Marshal(broker.Message{ID: n.ID})
	if err != nil {
		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	confirm, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, broker.ExchangeMain, string(n.Channel), false, false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			MessageId:    n.ID,
			Timestamp:    time.Now(),
			Body:         body,
		})
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}
	ok, err := confirm.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait for confirm: %w", err)
	}
	if !ok {
		return fmt.Errorf("broker nacked message %s", n.ID)
	}
	return nil
}

func (p *Publisher) Close() error { return p.ch.Close() }
