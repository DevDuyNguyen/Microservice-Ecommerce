package OutputAdapters

import (
	"context"
	"errors"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const confirmTimeout = 5 * time.Second

// ErrNoQueueForMessage: RabbitMQ works, but no queue is bound to the routing key yet
var ErrNoQueueForMessage = errors.New("No queue is bound to the routing key")

// RabbitMQPublisher connects on the first message and reconnects after an error.
// It is not concurrency-safe: only the outbox relayer uses it, from one goroutine.
type RabbitMQPublisher struct {
	uri      string
	exchange string
	conn     *amqp.Connection
	ch       *amqp.Channel
	returns  chan amqp.Return
}

func NewRabbitMQPublisher(uri string, exchange string) *RabbitMQPublisher {
	if uri == "" || exchange == "" {
		log.Panic("RabbitMQ uri or exchange is not provided")
	}
	return &RabbitMQPublisher{uri: uri, exchange: exchange}
}

func (p *RabbitMQPublisher) connect() error {
	if p.ch != nil && !p.ch.IsClosed() {
		return nil
	}
	p.Close()

	var err error
	if p.conn, err = amqp.Dial(p.uri); err != nil {
		return err
	}
	if p.ch, err = p.conn.Channel(); err != nil {
		return err
	}
	// name, type, durable, auto-deleted, internal, no-wait, arguments
	if err = p.ch.ExchangeDeclare(p.exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	p.returns = p.ch.NotifyReturn(make(chan amqp.Return, 1))
	return p.ch.Confirm(false)
}

func (p *RabbitMQPublisher) Close() {
	if p.conn != nil {
		p.conn.Close()
	}
	p.conn, p.ch = nil, nil
}

// Publish returns nil only when RabbitMQ has stored the message in a queue
func (p *RabbitMQPublisher) Publish(ctx context.Context, routing_key string, body string) error {
	err := p.publish(ctx, routing_key, body)
	if err != nil && !errors.Is(err, ErrNoQueueForMessage) {
		p.Close() // start again with a new connection next time
	}
	return err
}

func (p *RabbitMQPublisher) publish(ctx context.Context, routing_key string, body string) error {
	if err := p.connect(); err != nil {
		return err
	}
	// mandatory=true: RabbitMQ gives the message back instead of silently dropping it when there is no queue
	confirm, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, p.exchange, routing_key, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         []byte(body),
	})
	if err != nil {
		return err
	}

	wait_ctx, cancel := context.WithTimeout(ctx, confirmTimeout)
	defer cancel()
	acked, err := confirm.WaitContext(wait_ctx)
	if err != nil {
		return err
	}
	if !acked {
		return errors.New("RabbitMQ refused the message")
	}

	// a returned message is always received before its confirmation
	select {
	case <-p.returns:
		return ErrNoQueueForMessage
	default:
		return nil
	}
}
