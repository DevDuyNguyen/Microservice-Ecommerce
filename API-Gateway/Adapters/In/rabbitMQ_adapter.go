package InputAdapters

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	InputPorts "API-Gateway/Ports/In"
	MyLogger "API-Gateway/helpers/Logger"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQAdapter struct {
	rabbitmqConnection *amqp.Connection
	logger MyLogger.LoggerI
	rabbitMQQueue amqp.Queue
	forUpdatingCustomerInfoByCustomerServiceEvents InputPorts.ForUpdatingCustomerInfoByCustomerServiceEvents
}

func NewRabbitMQAdapter(
	logger MyLogger.LoggerI,
	forUpdatingCustomerInfoByCustomerServiceEvents InputPorts.ForUpdatingCustomerInfoByCustomerServiceEvents,
) (*RabbitMQAdapter){
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forUpdatingCustomerInfoByCustomerServiceEvents==nil{
		log.Panicf("ForUpdatingCustomerInfoByCustomerServiceEvents is not provided")
	}
	
	conn, err := connectToRabbitMQ()
	if err!=nil{
		log.Panicf("Cannot connect to rabbitmq, error: %v", err)
	}

	adapter:=RabbitMQAdapter{
		logger: logger,
		rabbitmqConnection: conn,
		forUpdatingCustomerInfoByCustomerServiceEvents: forUpdatingCustomerInfoByCustomerServiceEvents,
	}
	//initialize the rabbitmq
	noGoRoutine:=1
	end_signal_chan:=make(chan int)
	go adapter.initializeRabbitMQForHandlingCustomerAccountUpdateEvents(end_signal_chan)
	for ; noGoRoutine>0; noGoRoutine=noGoRoutine-1{
		<-end_signal_chan
	}

	return &adapter
}
func connectToRabbitMQ() (*amqp.Connection, error){
	noConnectionAmtempt, err:=strconv.Atoi(os.Getenv("NO_RABBITMQ_CONNECTION_AMTEMPT"))
	if err!=nil{
		return nil, err
	}
	coolDownTime, err:=strconv.Atoi(os.Getenv("RABBITMQ_CONNECTION_AMTEMPT_COOLDOWN_TIME"))
	if err!=nil{
		return nil, err
	}

	var connectionError error
	for i:=0; i<noConnectionAmtempt; i=i+1{
		conn,err:= amqp.Dial(os.Getenv("RABBIT_MQ_URI"))
		if err==nil{
			log.Println("Successfully connecting to rabbitmq")
			return conn, nil
		}else{
			log.Printf("Connection fails, retry after %d seconds", coolDownTime)
			connectionError=err
			time.Sleep(time.Second*time.Duration(coolDownTime))
		}
	}

	return nil, errors.New(fmt.Sprintf("Connection fails after %d tries. Error: %s", noConnectionAmtempt,connectionError.Error()))
}

func (a *RabbitMQAdapter) initializeRabbitMQForHandlingCustomerAccountUpdateEvents(end_signal_chan chan <-int) (error){
	defer func(){
		end_signal_chan<-1
	}()
	
	//open an exclusive channel for this go routine
	ch, err := a.rabbitmqConnection.Channel()
	if err != nil {
		log.Panicf("Cannot get rabbitmq channel, error: %v", err)
	}
	defer ch.Close()

	//declare an exchange that customer sevice publishes customer account update events
	customer_update_event_exchange:=os.Getenv("EXCHANGE_NAME_FOR_CUSTOMER_ACCOUNT_UPDATE_EVENT")
	err = ch.ExchangeDeclare(
		customer_update_event_exchange,   // name
		"topic", // type
		true,     // durability
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)
	if err!=nil{
		log.Panicf("Cannot create exchange, error: %v", err)
	}

	//declare a queue for listening of incoming customer update events
	a.rabbitMQQueue, err = ch.QueueDeclare(
		os.Getenv("QUEUE_NAME_FOR_LISTEN_TO_ACCOUNT_UPDATE_EVENT"), // name
		true,    // durability
		false,   // delete when unused
		false,   // exclusive
		false,   // no-wait
		amqp.Table{
			amqp.QueueTypeArg: amqp.QueueTypeQuorum,
		},
	)
	if err!=nil{
		log.Panicf("Cannot create queue, error: %v", err)
	}

	//bind api gateway's queue to customer service's exchange to listen for new customer
	err = ch.QueueBind(
		a.rabbitMQQueue.Name, // queue name
		os.Getenv("NEW_CUSTOMER_BIND_KEY"),// routing key
		customer_update_event_exchange, // exchange
		false, //noWait 
		nil, //arguments
	)
	if err!=nil{
		log.Panicf("Cannot bind a queue to an exchange, error: %v", err)
	}

	//bind api gateway's queue to customer service's exchange to listen for customer's status update
	err = ch.QueueBind(
		a.rabbitMQQueue.Name, // queue name
		os.Getenv("CUSTOMER_STATUS_UPDATE_BIND_KEY"),// routing key
		customer_update_event_exchange, // exchange
		false, //noWait 
		nil, //arguments
	)
	if err!=nil{
		log.Panicf("Cannot bind a queue to an exchange, error: %v", err)
	}

	//bind api gateway's queue to customer service's exchange to listen for customer's password update
	err = ch.QueueBind(
		a.rabbitMQQueue.Name, // queue name
		os.Getenv("CUSTOMER_PASSWORD_UPDATE_BIND_KEY"),// routing key
		customer_update_event_exchange, // exchange
		false, //noWait 
		nil, //arguments
	)
	if err!=nil{
		log.Panicf("Cannot bind a queue to an exchange, error: %v", err)
	}

	return nil
}

func (a *RabbitMQAdapter) CloseRabbitMQConnection() (error){
	err:=a.rabbitmqConnection.Close()
	if err!=nil{
		return err
	}
	return nil
}

func (a *RabbitMQAdapter) HandlingCustomerAccountUpdateEvents(end_signal_channel chan<- int) {
	//open an exclusive channel for this go routine
	ch, err := a.rabbitmqConnection.Channel()
	if err != nil {
		log.Fatal(err)
	}
	defer ch.Close()

	//broker can only send 100 messages without acknowledgement
	err=ch.Qos(100, 0, false)
	if err!=nil{
		log.Fatal(err)
	}


	//register to email-notification-queue
	msgs, err := ch.Consume(
		a.rabbitMQQueue.Name, // queue
		"",     // consumer
		false,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err!=nil{
		log.Panicf("Cannot register to a queue, error: %v", err)
	}

	//handling the email notification requests
	for msg := range msgs{
		switch msg.RoutingKey{
		case os.Getenv("NEW_CUSTOMER_BIND_KEY"):
			var customer DomainObjects.Customer
			err:=json.Unmarshal([]byte(msg.Body), &customer)
			if err!=nil{
				a.logger.PrintError("Cannot unmarshal customer", nil)
				msg.Nack(false, true)
			}

			err=a.forUpdatingCustomerInfoByCustomerServiceEvents.HandleNewCustomerEvent(customer)
			if err!=nil{
				if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
					a.logger.PrintError(err.Error(), nil)
				} else{
					log.Panicf("Unknown error: %v", err)
				}
				msg.Nack(false, true)
			}
			msg.Ack(false)
		case os.Getenv("CUSTOMER_STATUS_UPDATE_BIND_KEY"):
			mess:=struct{
				ID int64 `json:"id"`
				State string `json:"state"`
			}{}
			
			err:=json.Unmarshal(msg.Body, &mess)
			if err!=nil{
				a.logger.PrintError("Cannot unmarshal customer", nil)
				msg.Nack(false, true)
			}
			
			if 
			mess.State!=string(DomainObjects.Active)&&
			mess.State!=string(DomainObjects.UnActivated)&&
			mess.State!=string(DomainObjects.InActive){
				log.Panicf("Unknown customer status: %s", mess.State)
			}

			err=a.forUpdatingCustomerInfoByCustomerServiceEvents.HandleCustomerStatusUpdate(mess.ID, DomainObjects.Statuses(mess.State))
			if err!=nil{
				if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
					a.logger.PrintError(err.Error(), nil)
				} else{
					log.Panicf("Unknown error: %v", err)
				}
				msg.Nack(false, true)
			}
			msg.Ack(false)
		case os.Getenv("CUSTOMER_PASSWORD_UPDATE_BIND_KEY"):
			mess:=struct{
				ID int64 `json:"id"`
				Password string `json:"password"`
				UpdateTime time.Time `json:"update_time"`
			}{}
			
			err:=json.Unmarshal(msg.Body, &mess)
			if err!=nil{
				a.logger.PrintError("Cannot unmarshal customer", nil)
				msg.Nack(false, true)
			}

			err=a.forUpdatingCustomerInfoByCustomerServiceEvents.HandleCustomerPasswordChange(mess.ID, mess.UpdateTime)
			if err!=nil{
				if errors.Is(err,InputPorts.ErrSomethingWentWrongInInPutPortExecution){
					a.logger.PrintError(err.Error(), nil)
				} else{
					log.Panicf("Unknown error: %v", err)
				}
				msg.Nack(false, true)
			}
			msg.Ack(false)
		default:
			log.Panic("Unknown registered topic: %s", msg.RoutingKey)
		}
	}

	end_signal_channel<-1
}