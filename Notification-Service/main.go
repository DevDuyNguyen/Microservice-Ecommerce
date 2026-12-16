package main

import (
	InputAdapters "NotificationService/Adapters/In"
	OutputAdapters "NotificationService/Adapters/Out"
	services "NotificationService/Application/Domain/Services"
	"log"
)

func main() {
	for_sending_an_email_output_port,err:=OutputAdapters.NewMailServiceAdapter()
	if err!=nil{
		log.Fatal(err)
	}

	sending_email_notification_service,err:= services.NewSendingMailNotificationService(for_sending_an_email_output_port)
	if err!=nil{
		log.Fatal(err)
	}

	rabbit_mq_adapter,err:= InputAdapters.NewRabbitMQAdapter(sending_email_notification_service)
	if err!=nil{
		log.Fatal(err)
	}

	end_signal_channel:=make(chan int)
	
	go rabbit_mq_adapter.HandlingRequestForEmailNotification((end_signal_channel))
	for i:=1; i>0; i-=1{
		<-end_signal_channel
	}

	err=rabbit_mq_adapter.CloseRabbitMQConnection()
	if err!=nil{
		log.Fatal(err)
	}

}