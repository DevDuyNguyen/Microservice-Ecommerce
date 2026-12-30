package InputAdapters

import (
	DomainObjects "Inventory-Service/Application/Domain/Domain-Objects"
	Services "Inventory-Service/Application/Domain/Services"
	InputPorts "Inventory-Service/Application/Ports/In"
	MyLogger "Inventory-Service/helpers/Logger"
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const retryDelay = 5 * time.Second

// RabbitMQAdapter receives the stock commands of the order saga
type RabbitMQAdapter struct {
	uri                     string
	exchange                string
	queue                   string
	forHandlingStockCommand InputPorts.ForHandlingStockCommand
	logger                  MyLogger.LoggerI
}

func NewRabbitMQAdapter(uri string, exchange string, queue string, forHandlingStockCommand InputPorts.ForHandlingStockCommand, logger MyLogger.LoggerI) *RabbitMQAdapter {
	if uri == "" || exchange == "" || queue == "" {
		log.Panic("RabbitMQ uri, exchange or queue is not provided")
	}
	if forHandlingStockCommand == nil {
		log.Panic("ForHandlingStockCommand is not provided")
	}
	if logger == nil {
		log.Panic("Logger is not provided")
	}
	return &RabbitMQAdapter{uri: uri, exchange: exchange, queue: queue, forHandlingStockCommand: forHandlingStockCommand, logger: logger}
}

// Run consumes until ctx is done and reconnects when the connection is lost, run it in a goroutine
func (a *RabbitMQAdapter) Run(ctx context.Context) {
	for ctx.Err() == nil {
		err := a.consume(ctx)
		if ctx.Err() != nil {
			return
		}
		a.logger.PrintError(err.Error(), map[string]string{"location": "RabbitMQAdapter.consume()"})
		wait(ctx, retryDelay)
	}
}

func wait(ctx context.Context, delay time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(delay):
	}
}

func (a *RabbitMQAdapter) consume(ctx context.Context) error {
	conn, err := amqp.Dial(a.uri)
	if err != nil {
		return err
	}
	defer conn.Close()
	ch, err := conn.Channel()
	if err != nil {
		return err
	}

	// name, type, durable, auto-deleted, internal, no-wait, arguments
	if err = ch.ExchangeDeclare(a.exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	// name, durable, auto-deleted, exclusive, no-wait, arguments
	if _, err = ch.QueueDeclare(a.queue, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg: amqp.QueueTypeQuorum,
	}); err != nil {
		return err
	}
	for _, command := range []DomainObjects.SagaCommand{DomainObjects.ReserveStock, DomainObjects.ReleaseStock} {
		if err = ch.QueueBind(a.queue, string(command), a.exchange, false, nil); err != nil {
			return err
		}
	}
	if err = ch.Qos(10, 0, false); err != nil {
		return err
	}
	// queue, consumer, auto-ack, exclusive, no-local, no-wait, arguments
	msgs, err := ch.ConsumeWithContext(ctx, a.queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for msg := range msgs {
		a.process(ctx, ch, msg)
	}
	return errors.New("RabbitMQ channel is closed")
}

func (a *RabbitMQAdapter) process(ctx context.Context, ch *amqp.Channel, msg amqp.Delivery) {
	for {
		err := a.handle(ctx, msg.RoutingKey, msg.Body)
		if err == nil {
			msg.Ack(false)
			return
		}
		if !errors.Is(err, Services.ErrSomethingWentWrong) {
			// the message itself is wrong, trying again is useless
			a.logger.PrintError(err.Error(), map[string]string{"routing_key": msg.RoutingKey, "dropped_message": string(msg.Body)})
			msg.Nack(false, false)
			return
		}
		// Temporary problem (e.g. database is down): try again here instead of requeueing,
		// because a quorum queue drops a message after too many requeues.
		wait(ctx, retryDelay)
		if ctx.Err() != nil || ch.IsClosed() {
			return // not acked, so RabbitMQ will deliver it again
		}
	}
}

func (a *RabbitMQAdapter) handle(ctx context.Context, routing_key string, body []byte) error {
	var command DomainObjects.StockCommand
	if err := json.Unmarshal(body, &command); err != nil {
		return err
	}
	return a.forHandlingStockCommand.HandleStockCommand(ctx, DomainObjects.SagaCommand(routing_key), command)
}
