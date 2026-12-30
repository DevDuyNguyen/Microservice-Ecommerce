package main

import (
	InputAdapters "Inventory-Service/Adapters/In"
	OutputAdapters "Inventory-Service/Adapters/Out"
	Services "Inventory-Service/Application/Domain/Services"
	MyLogger "Inventory-Service/helpers/Logger"
	"context"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

// This main function is the CompositionRoot
func main() {
	if os.Getenv("IS_CONTAINERIZED") == "" {
		if err := godotenv.Load(); err != nil {
			log.Panic("no .env file found")
		}
	}

	logger, err := MyLogger.New(os.Stderr, MyLogger.LevelError)
	if err != nil {
		log.Panicf("Creating logger ends with error: %v", err)
	}

	dbMgr, err := OutputAdapters.NewDatabaseManager()
	if err != nil {
		log.Panic(err)
	}
	if err = dbMgr.ConnectToDatabase(); err != nil {
		log.Panic(err)
	}

	rabbitmq_uri := os.Getenv("RABBIT_MQ_URI")
	exchange := os.Getenv("ORDER_SAGA_EXCHANGE")

	stockDAO := OutputAdapters.NewStockDAO(dbMgr, logger)
	handlingStockCommandService := Services.NewHandlingStockCommandService(stockDAO)
	publisher := OutputAdapters.NewRabbitMQPublisher(rabbitmq_uri, exchange)
	outbox_relayer := OutputAdapters.NewOutboxRelayer(dbMgr, publisher, logger)
	rabbitmq_adapter := InputAdapters.NewRabbitMQAdapter(rabbitmq_uri, exchange, os.Getenv("STOCK_COMMAND_QUEUE"), handlingStockCommandService, logger)

	fmt.Println("Inventory Service starts")
	go outbox_relayer.Run(context.Background())
	rabbitmq_adapter.Run(context.Background())
}
