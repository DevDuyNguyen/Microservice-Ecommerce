package OutputAdapters

import (
	OutputPorts "Customer-Service-Message-Relayer/Application/Ports/Out"
	MyLogger "Customer-Service-Message-Relayer/helpers/Logger"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// type Email struct {
// 	From    string `json:"from"`
// 	To      string `json:"to"`
// 	Subject string `json:"subject"`
// 	Body    string `json:"body"`
// }

//implement interface ForPublisingCommandMessage( output port for publising command message)
type RabbitMQAdapter struct{
	rabbitmqConnection * amqp.Connection
	logger MyLogger.LoggerI
}

type ExchangeAndRoutingKey struct{
	exchange string
	routing_key string
	exchange_type string
}

var EventType2ExchangeAndRoutingKey map[string]ExchangeAndRoutingKey

func NewRabbitMQAdapter(logger MyLogger.LoggerI) (*RabbitMQAdapter,error){
	EventType2ExchangeAndRoutingKey=map[string]ExchangeAndRoutingKey{
		os.Getenv("VERIFICATION_EMAIL_NOTIFICATION_COMMAND_TYPE"):{
			exchange: os.Getenv("VERIFICATION_EMAIL_NOTIFICATION_COMMAND_EXCHANGE"),
			routing_key: os.Getenv("VERIFICATION_EMAIL_NOTIFICATION_COMMAND_ROUTING_KEY"),
			exchange_type: os.Getenv("VERIFICATION_EMAIL_NOTIFICATION_COMMAND_EXCHANGE_TYPE"),
		},
		os.Getenv("CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_TYPE"):{
			exchange: os.Getenv("CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_EXCHANGE"),
			routing_key: os.Getenv("CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_ROUTING_KEY"),
			exchange_type: os.Getenv("CREATE_NEW_CUSTOMER_ACCOUNT_EVENT_EXCHANGE_TYPE"),
		},
		os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_TYPE"):{
			exchange: os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_EXCHANGE"),
			routing_key: os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_ROUTING_KEY"),
			exchange_type: os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_EXCHANGE_TYPE"),
		},
		os.Getenv("CUSTOMER_PASSWORD_UPDATE_EVENT_TYPE"):{
			exchange: os.Getenv("CUSTOMER_PASSWORD_UPDATE_EVENT_EXCHANGE"),
			routing_key: os.Getenv("CUSTOMER_PASSWORD_UPDATE_EVENT_ROUTING_KEY"),
			exchange_type: os.Getenv("CUSTOMER_STATUS_UPDATE_EVENT_EXCHANGE_TYPE"),
		},
	}

	if logger==nil{
		log.Panic("Logger is not provided")
	}
	
	conn, err := connectToRabbitMQ()
	if err!=nil{
		log.Panicf("Cannot connect to rabbitmq, error: %v", err)
	}

	adapter:=RabbitMQAdapter{
		rabbitmqConnection: conn,
		logger: logger,
	}
	//initialize the rabbitmq
	noGoRoutine:=1
	end_signal_chan:=make(chan int)
	go adapter.initializeRabbitMQ(end_signal_chan)
	for ; noGoRoutine>0; noGoRoutine=noGoRoutine-1{
		<-end_signal_chan
	}

	return &adapter, nil
}

func connectToRabbitMQ() (*amqp.Connection, error){
	noConnectionAmtempt, err:=strconv.Atoi(os.Getenv("NO_RABBITMQ_CONNECTION_AMTEMPT"))
	if err!=nil{
		log.Panicf("Unknown error: %v", err)
	}
	coolDownTime, err:=strconv.Atoi(os.Getenv("RABBITMQ_CONNECTION_AMTEMPT_COOLDOWN_TIME"))
	if err!=nil{
		log.Panicf("Unknown error: %v", err)
	}

	heartbeat, err:=strconv.Atoi(os.Getenv("HEARTBEAT"))
	if err!=nil{
		log.Panicf("%v", err)
	}

	var connectionError error
	for i:=0; i<noConnectionAmtempt; i=i+1{
		conn,err:= amqp.DialConfig(os.Getenv("RABBIT_MQ_URI"), amqp.Config{
			Heartbeat: time.Duration(heartbeat) * time.Second,
			Locale:    "en_US",
		})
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

func (a *RabbitMQAdapter) initializeRabbitMQ(end_signal_chan chan <-int) (error){
	defer func(){
		end_signal_chan<-1
	}()
	
	//open an exclusive channel for this go routine
	ch, err := a.rabbitmqConnection.Channel()
	if err != nil {
		log.Panicf("Cannot get rabbitmq channel, error: %v", err)
	}
	defer ch.Close()

	for _, exchange_and_routingkey:= range EventType2ExchangeAndRoutingKey{
		//declare an exchange that clients can publish message to notification service
		err = ch.ExchangeDeclare(
			exchange_and_routingkey.exchange,   // name
			exchange_and_routingkey.exchange_type, // type
			true,     // durability
			false,    // auto-deleted
			false,    // internal
			false,    // no-wait
			nil,      // arguments
		)
		if err!=nil{
			log.Panicf("Cannot create exchange, error: %v", err)
		}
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

func (a *RabbitMQAdapter) PublishMessage(message OutputPorts.EventMessage) (bool,error){
	//open an exclusive channel for this go routine
	ch, err := a.rabbitmqConnection.Channel()
	if err != nil {
		log.Panicf("Cannot open a rabbitmq channel, error: %v", err)
	}
	defer ch.Close()

	err=ch.Confirm(false)
	if err != nil {
		log.Panicf("Cannot put channel in confirm mode, error: %v", err)
	}

	const confirmTimeout = 5 * time.Second
	confirm, err := ch.PublishWithDeferredConfirmWithContext(
		context.TODO(),
		EventType2ExchangeAndRoutingKey[message.EventType].exchange,
		EventType2ExchangeAndRoutingKey[message.EventType].routing_key, 
		false, 
		false, 
		amqp.Publishing {
			ContentType: "application/json",
			Body:        []byte(message.Message),
		},
	)
	if err!=nil{
		a.logger.PrintError(err.Error(), map[string]string{"location":"RabbitMQAdapter.PublishCommandForCustomerAccountEmailVerification()"})
		return false, ErrSomeThingWentWrong
	}

	// Wait for the confirmation, with a per-wait timeout
	ctx, cancel := context.WithTimeout(context.TODO(), confirmTimeout)
	acked, err := confirm.WaitContext(ctx)
	cancel()
	if err != nil {
		a.logger.PrintError(err.Error(), map[string]string{"location":"RabbitMQAdapter.PublishCommandForCustomerAccountEmailVerification()"})
		return false, ErrSomeThingWentWrong
	}
	if !acked {
		return false, nil
	} else{
		return true, nil
	}
}

//[not done: have not learnt about Mandatory=true when publishing a message to an exchange]
// func (a *RabbitMQAdapter) PublishCommandForCustomerAccountEmailVerification(command OutputPorts.CommandMessage) (bool,error){
// 	//open an exclusive channel for this go routine
// 	ch, err := a.rabbitmqConnection.Channel()
// 	if err != nil {
// 		log.Panicf("Cannot open a rabbitmq channel, error: %v", err)
// 	}
// 	defer ch.Close()

// 	err=ch.Confirm(false)
// 	if err != nil {
// 		log.Panicf("Cannot put channel in confirm mode, error: %v", err)
// 	}

// 	const confirmTimeout = 5 * time.Second
// 	confirm, err := ch.PublishWithDeferredConfirmWithContext(
// 		context.TODO(),
// 		os.Getenv("EMAIL_NOTIFICATION_EXCHANGE_NAME"),
// 		os.Getenv("EMAIL_NOTIFICATION_BINDING_KEY"), 
// 		false, 
// 		false, 
// 		amqp.Publishing {
// 			ContentType: "application/json",
// 			Body:        []byte(command.Message),
// 		},
// 	)
// 	if err!=nil{
// 		a.logger.PrintError(err.Error(), map[string]string{"location":"RabbitMQAdapter.PublishCommandForCustomerAccountEmailVerification()"})
// 		return false, ErrSomeThingWentWrong
// 	}

// 	// Wait for the confirmation, with a per-wait timeout
// 	ctx, cancel := context.WithTimeout(context.TODO(), confirmTimeout)
// 	acked, err := confirm.WaitContext(ctx)
// 	cancel()
// 	if err != nil {
// 		a.logger.PrintError(err.Error(), map[string]string{"location":"RabbitMQAdapter.PublishCommandForCustomerAccountEmailVerification()"})
// 		return false, ErrSomeThingWentWrong
// 	}
// 	if !acked {
// 		return false, nil
// 	} else{
// 		return true, nil
// 	}
// }