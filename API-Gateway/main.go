package main

import (
	InputAdapters "API-Gateway/Adapters/In"
	OutputAdapters "API-Gateway/Adapters/Out"
	"API-Gateway/Application/Services"
	MyLogger "API-Gateway/helpers/Logger"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver

	"github.com/joho/godotenv"
)

func main() {
	// Load the default ".env" file from the current directory.
	if os.Getenv("IS_CONTAINERIZED")==""{
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found, using existing environment variables")
		}
	} else{
		fmt.Println("App is started in containerized environment")
	}

	dbMgr, err:=OutputAdapters.NewDatabaseManager()
	if err!=nil{
		log.Panicf("%v", err)
	}
	err=dbMgr.ConnectToDatabase()
	if err!=nil{
		log.Panicf("%v", err)
	}

	logger,err:= MyLogger.New(os.Stderr, MyLogger.LevelError)
	
	forCRUDCustomerAccount, err := OutputAdapters.NewCustomerDAO(dbMgr, logger)
	if err!=nil{
		log.Panicf("%v", err)
	}

	forUpdatingCustomerInfoByCustomerServiceEvents:=Services.NewHandleCustomerUpdateEventService(logger, forCRUDCustomerAccount)

	rabbitmq_adapter:= InputAdapters.NewRabbitMQAdapter(logger, forUpdatingCustomerInfoByCustomerServiceEvents)

	end_signal_channel:=make(chan int)
	go rabbitmq_adapter.HandlingCustomerAccountUpdateEvents(end_signal_channel)
	for i:=1; i>0; i-=1{
		<-end_signal_channel
	}

	err=rabbitmq_adapter.CloseRabbitMQConnection()
	if err!=nil{
		log.Fatal(err)
	}

}