package InputAdapters

import (
	DomainObjects "NotificationService/Application/Domain/Domain-Objects"
	services "NotificationService/Application/Domain/Services"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type rabbitMQAdapter struct {
	rabbitmqConnection *amqp.Connection
	sendingMailNotificationService *services.SendingMailNotificationService
}

func NewRabbitMQAdapter(sendingMailNotificationService *services.SendingMailNotificationService) (*rabbitMQAdapter,error){
	if sendingMailNotificationService==nil{
		return nil, errors.New("SendingMailNotificationService is not provided")
	}
	
	conn, err := connectToRabbitMQ()
	if err!=nil{
		log.Fatal(err)
	}

	return &rabbitMQAdapter{
		rabbitmqConnection: conn,
		sendingMailNotificationService: sendingMailNotificationService,
	}, nil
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

func (a *rabbitMQAdapter) CloseRabbitMQConnection() (error){
	err:=a.rabbitmqConnection.Close()
	if err!=nil{
		return err
	}
	return nil
}

func (a *rabbitMQAdapter) HandlingRequestForEmailNotification(end_signal_channel chan<- int) {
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

	//declare an exchange that clients can publish message to notification service
	exchange_name:=os.Getenv("EMAIL_NOTIFICATION_EXCHANGE_NAME")
	err = ch.ExchangeDeclare(
		exchange_name,   // name
		"direct", // type
		true,     // durability
		false,    // auto-deleted
		false,    // internal
		false,    // no-wait
		nil,      // arguments
	)
	if err!=nil{
		log.Fatal(err)
	}

	//declare a queue for listening of incoming email notification request
	q, err := ch.QueueDeclare(
		os.Getenv("EMAIL_NOTIFICATION_QUEUE_NAME"), // name
		true,    // durability
		false,   // delete when unused
		false,   // exclusive
		false,   // no-wait
		amqp.Table{
			amqp.QueueTypeArg: amqp.QueueTypeQuorum,
		},
	)
	if err!=nil{
		log.Fatal(err)
	}
	
	//bind email notification queue to email notification exchange
	err = ch.QueueBind(
		q.Name, // queue name
		os.Getenv("EMAIL_NOTIFICATION_BINDING_KEY"),// routing key
		exchange_name, // exchange
		false, //noWait 
		nil, //arguments
	)
	if err!=nil{
		log.Fatal(err)
	}

	//register to email-notification-queue
	msgs, err := ch.Consume(
		q.Name, // queue
		"",     // consumer
		false,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err!=nil{
		log.Fatal(err)
	}

	//handling the email notification requests
	for msg := range msgs{
		var email DomainObjects.Email
		err:=json.Unmarshal([]byte(msg.Body), &email)
		if err!=nil{
			log.Println(err)
		}

		err= a.sendingMailNotificationService.SendANotificationViaEmail(email)
		if err!=nil{
			log.Fatal(err)
		}
	}

	end_signal_channel<-1

}