package InputAdapters

import (
	MyLogger "API-GateWay-v2/Helpers/Logger"
	InputPorts "API-GateWay-v2/Ports/In"
	DomainObjects "API-GateWay-v2/Application/Domain-Objects"
	"os"
	"time"
	"strconv"
	"log"
	"errors"
	"fmt"
	"encoding/json"
	amqp "github.com/rabbitmq/amqp091-go"
)

const requeueDelay = 5 * time.Second

type RabbitMQAdapter struct {
	conn *amqp.Connection
	queueName string
	logger MyLogger.LoggerI
	forUpdatingCustomerInfo InputPorts.ForUpdatingCustomerInfo
}

func NewRabbitMQAdapter(logger MyLogger.LoggerI, forUpdatingCustomerInfo InputPorts.ForUpdatingCustomerInfo) *RabbitMQAdapter {
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	if forUpdatingCustomerInfo == nil {
		log.Panicf("ForUpdatingCustomerInfo is not provided")
	}
	conn, err := connectToRabbitMQ()
	if err != nil {
		log.Panicf("Cannot connect to RabbitMQ: %v", err)
	}
	a := &RabbitMQAdapter{
		conn:                    conn,
		queueName:               os.Getenv("QUEUE_NAME_FOR_LISTEN_TO_ACCOUNT_UPDATE_EVENT"),
		logger:                  logger,
		forUpdatingCustomerInfo: forUpdatingCustomerInfo,
	}
	if err := a.declareQueue(); err != nil {
		log.Panicf("Cannot set up the RabbitMQ queue: %v", err)
	}
	return a
}

func connectToRabbitMQ() (*amqp.Connection, error) {
	attempts, err := strconv.Atoi(os.Getenv("NO_RABBITMQ_CONNECTION_AMTEMPT"))
	if err != nil {
		return nil, err
	}
	cooldown, err := strconv.Atoi(os.Getenv("RABBITMQ_CONNECTION_AMTEMPT_COOLDOWN_TIME"))
	if err != nil {
		return nil, err
	}
	for i := 1; i <= attempts; i++ {
		conn, err := amqp.Dial(os.Getenv("RABBIT_MQ_URI"))
		if err == nil {
			log.Println("RabbitMQ connected!!!")
			return conn, nil
		}
		log.Printf("Can't connect to RabbitMQ (%d/%d): %v", i, attempts, err)
		time.Sleep(time.Duration(cooldown) * time.Second)
	}
	return nil, errors.New("no connection attempt left")
}

// declareQueue creates the exchange and the queue, then binds them with the 3 routing keys
func (a *RabbitMQAdapter) declareQueue() error {
	ch, err := a.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	exchange := os.Getenv("EXCHANGE_NAME_FOR_CUSTOMER_ACCOUNT_UPDATE_EVENT")
	// name, type, durable, auto-deleted, internal, no-wait, arguments
	if err := ch.ExchangeDeclare(exchange, "topic", true, false, false, false, nil); err != nil {
		return err
	}
	// name, durable, auto-deleted, exclusive, no-wait, arguments
	if _, err := ch.QueueDeclare(a.queueName, true, false, false, false, amqp.Table{
		amqp.QueueTypeArg: amqp.QueueTypeQuorum,
	}); err != nil {
		return err
	}
	for _, key := range []string{
		os.Getenv("NEW_CUSTOMER_BIND_KEY"),
		os.Getenv("CUSTOMER_STATUS_UPDATE_BIND_KEY"),
		os.Getenv("CUSTOMER_PASSWORD_UPDATE_BIND_KEY"),
	} {
		if err := ch.QueueBind(a.queueName, key, exchange, false, nil); err != nil {
			return err
		}
	}
	return nil
}

// HandlingCustomerAccountUpdateEvents blocks until the channel is closed, run it in a goroutine
func (a *RabbitMQAdapter) HandlingCustomerAccountUpdateEvents(end_signal_channel chan<- int) {
	ch, err := a.conn.Channel()
	if err != nil {
		log.Panicf("Cannot open a RabbitMQ channel: %v", err)
	}
	defer ch.Close()

	// queue, consumer, auto-ack, exclusive, no-local, no-wait, arguments
	msgs, err := ch.Consume(a.queueName, "", false, false, false, false, nil)
	if err != nil {
		log.Panicf("Cannot consume the queue: %v", err)
	}
	for msg := range msgs {
		a.process(msg, requeueDelay)
	}

	a.logger.PrintError("RabbitMQ channel is closed, customer events are no longer received", nil)
	end_signal_channel <- 1
}

func (a *RabbitMQAdapter) process(msg amqp.Delivery, delay time.Duration) {
	err := a.handle(msg.RoutingKey, msg.Body)
	if err == nil {
		msg.Ack(false)
		return
	}
	a.logger.PrintError(err.Error(), map[string]string{"routing_key": msg.RoutingKey})

	if errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution) {
		// temporary problem (e.g. database is down): put the message back and try again
		time.Sleep(delay)
		msg.Nack(false, true)
		return
	}
	// the message itself is wrong, trying again is useless
	msg.Nack(false, false)
}

func (a *RabbitMQAdapter) handle(routing_key string, body []byte) error {
	switch routing_key {
	case os.Getenv("NEW_CUSTOMER_BIND_KEY"):
		var customer DomainObjects.Customer
		if err := json.Unmarshal(body, &customer); err != nil {
			return err
		}
		return a.forUpdatingCustomerInfo.HandleNewCustomerEvent(customer)

	case os.Getenv("CUSTOMER_STATUS_UPDATE_BIND_KEY"):
		var event struct {
			ID    int64                  `json:"id"`
			State DomainObjects.Statuses `json:"state"`
		}
		if err := json.Unmarshal(body, &event); err != nil {
			return err
		}
		switch event.State {
		case DomainObjects.Active, DomainObjects.InActive, DomainObjects.UnActivated:
			return a.forUpdatingCustomerInfo.HandleCustomerStatusUpdate(event.ID, event.State)
		default:
			return fmt.Errorf("unknown customer status: %q", event.State)
		}

	case os.Getenv("CUSTOMER_PASSWORD_UPDATE_BIND_KEY"):
		var event struct {
			ID         int64 `json:"id"`
			UpdateData struct {
				UpdateTime time.Time `json:"update_time"`
			} `json:"update_data"`
		}
		if err := json.Unmarshal(body, &event); err != nil {
			return err
		}
		return a.forUpdatingCustomerInfo.HandleCustomerPasswordChange(event.ID, event.UpdateData.UpdateTime)

	default:
		return fmt.Errorf("unknown routing key: %q", routing_key)
	}
}