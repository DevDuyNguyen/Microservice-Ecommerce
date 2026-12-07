// Package amqpconsumer is the inbound adapter that reads delivery jobs from
// RabbitMQ and drives in.DeliveryUseCase. It decides what happens to each
// message (ack / retry queue / DLQ) based on the use case result.
package amqpconsumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/in"
	"notification-service/internal/platform/broker"
)

const handleTimeout = 30 * time.Second

type Options struct {
	Channels    []domain.Channel
	Concurrency int // goroutines per queue
	Prefetch    int
	RetryDelay  time.Duration // selects the retry queue (must match DeclareTopology)
}

type Consumer struct {
	conn *amqp.Connection
	uc   in.DeliveryUseCase
	opts Options
	log  *slog.Logger

	pubMu sync.Mutex
	pubCh *amqp.Channel // separate channel for retry / DLQ publishes
}

func New(conn *amqp.Connection, uc in.DeliveryUseCase, opts Options, log *slog.Logger) *Consumer {
	if opts.Concurrency <= 0 {
		opts.Concurrency = 1
	}
	if opts.Prefetch <= 0 {
		opts.Prefetch = 10
	}
	if opts.RetryDelay <= 0 {
		opts.RetryDelay = 5 * time.Second
	}
	return &Consumer{conn: conn, uc: uc, opts: opts, log: log}
}

// Run consumes until ctx is cancelled (graceful: in-flight messages finish)
// or the connection drops.
func (c *Consumer) Run(ctx context.Context) error {
	ch, err := c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open consume channel: %w", err)
	}
	defer ch.Close()
	if err := ch.Qos(c.opts.Prefetch, 0, false); err != nil {
		return fmt.Errorf("set qos: %w", err)
	}

	c.pubCh, err = c.conn.Channel()
	if err != nil {
		return fmt.Errorf("open publish channel: %w", err)
	}
	defer c.pubCh.Close()

	var (
		wg   sync.WaitGroup
		tags []string
	)
	for _, channel := range c.opts.Channels {
		queue := broker.QueueFor(channel)
		tag := "worker-" + queue
		deliveries, err := ch.Consume(queue, tag, false, false, false, false, nil)
		if err != nil {
			return fmt.Errorf("consume %s: %w", queue, err)
		}
		tags = append(tags, tag)
		for range c.opts.Concurrency {
			wg.Go(func() {
				for d := range deliveries {
					c.handle(context.WithoutCancel(ctx), channel, d)
				}
			})
		}
		c.log.Info("consuming", "queue", queue, "concurrency", c.opts.Concurrency)
	}

	closed := c.conn.NotifyClose(make(chan *amqp.Error, 1))
	select {
	case <-ctx.Done():
		c.log.Info("shutting down consumer, waiting for in-flight messages")
		for _, tag := range tags {
			_ = ch.Cancel(tag, false) // closes the deliveries channels
		}
		wg.Wait()
		return nil
	case amqpErr := <-closed:
		return fmt.Errorf("rabbitmq connection closed: %v", amqpErr)
	}
}

func (c *Consumer) handle(ctx context.Context, channel domain.Channel, d amqp.Delivery) {
	ctx, cancel := context.WithTimeout(ctx, handleTimeout)
	defer cancel()

	var msg broker.Message
	if err := json.Unmarshal(d.Body, &msg); err != nil || msg.ID == "" {
		c.log.Error("malformed message, sending to DLQ", "body", string(d.Body))
		c.toDLQ(ctx, channel, d, "malformed message")
		return
	}
	log := c.log.With("id", msg.ID, "channel", channel)

	err := c.uc.Deliver(ctx, msg.ID)
	switch {
	case err == nil:
		_ = d.Ack(false)
	case errors.Is(err, domain.ErrNotFound):
		log.Warn("notification not found, dropping message")
		_ = d.Ack(false)
	case errors.Is(err, in.ErrGiveUp):
		log.Error("delivery failed permanently, sending to DLQ")
		c.toDLQ(ctx, channel, d, err.Error())
	case errors.Is(err, in.ErrRetryLater):
		log.Info("scheduling retry", "in", c.opts.RetryDelay)
		c.toRetry(ctx, channel, d)
	default:
		// Infrastructure problem (e.g. database down): retry later.
		log.Error("delivery error, scheduling retry", "error", err)
		c.toRetry(ctx, channel, d)
	}
}

// toRetry parks the message in the channel's delay queue; when its TTL
// expires RabbitMQ dead-letters it back to the work queue.
func (c *Consumer) toRetry(ctx context.Context, channel domain.Channel, d amqp.Delivery) {
	c.republish(ctx, d, "", broker.RetryQueueFor(channel, c.opts.RetryDelay), amqp.Publishing{})
}

func (c *Consumer) toDLQ(ctx context.Context, channel domain.Channel, d amqp.Delivery, reason string) {
	c.republish(ctx, d, "", broker.QueueDLQ, amqp.Publishing{
		Headers: amqp.Table{
			"x-error":            reason,
			"x-original-queue":   broker.QueueFor(channel),
			"x-dead-lettered-at": time.Now().UTC().Format(time.RFC3339),
		},
	})
}

// republish copies d into a new message (msg supplies Headers / Expiration)
// and acks the original once the copy is published.
func (c *Consumer) republish(ctx context.Context, d amqp.Delivery, exchange, key string, msg amqp.Publishing) {
	msg.ContentType = d.ContentType
	msg.DeliveryMode = amqp.Persistent
	msg.MessageId = d.MessageId
	msg.Timestamp = time.Now()
	msg.Body = d.Body

	c.pubMu.Lock()
	err := c.pubCh.PublishWithContext(ctx, exchange, key, false, false, msg)
	c.pubMu.Unlock()

	if err != nil {
		// Could not move it; put it back on the original queue instead of losing it.
		c.log.Error("republish failed, requeueing", "exchange", exchange, "key", key, "error", err)
		_ = d.Nack(false, true)
		return
	}
	_ = d.Ack(false)
}
