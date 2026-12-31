package main

import (
	OutputAdapters "Customer-Service-Message-Relayer/Adapters/Out"
	services "Customer-Service-Message-Relayer/Application/Domain/Services"
	MyLogger "Customer-Service-Message-Relayer/helpers/Logger"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

func onErr(err error){
	if err!=nil{
		log.Panicf("Unknown error: %v", err)
	}
}

func main() {
	
	// Load the default ".env" file from the current directory.
	if os.Getenv("IS_CONTAINERIZED")==""{
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found, using existing environment variables")
		}
	} else{
		fmt.Println("App is started in containerized environment")
	}

	dbMgr, err := OutputAdapters.NewDatabaseManager()
	onErr(err)
	err=dbMgr.ConnectToDatabase()
	if err!=nil{
		log.Panicf("Unknown error: %v", err)
	}

	logger, err:=MyLogger.New(os.Stderr, MyLogger.LevelError)
	onErr(err)

	forPublisingCommandMessage, err:= OutputAdapters.NewRabbitMQAdapter(logger)
	onErr(err)

	forRetrievingToBeRelayedMessage, err:= OutputAdapters.NewCustomerRelayMessageRetriever(dbMgr, logger)
	onErr(err)

	messageRelayingService:= services.NewMessageRelayingService(
		forRetrievingToBeRelayedMessage,
		forPublisingCommandMessage,
		logger,
	)
	onErr(err)

	err=messageRelayingService.StartRelayingMessages()
	onErr(err)
}