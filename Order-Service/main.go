package main

import (
	InputAdapters "Order-Service/Adapters/In"
	OutputAdapters "Order-Service/Adapters/Out"
	Services "Order-Service/Application/Domain/Services"
	MyLogger "Order-Service/helpers/Logger"
	"context"
	"fmt"
	"log"
	"net/http"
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

	orderDAO := OutputAdapters.NewOrderDAO(dbMgr, logger)
	creatingOrderService := Services.NewCreatingOrderService(orderDAO)
	https_adapter := InputAdapters.NewHTTPSAdapter(creatingOrderService, logger)

	// order saga: outbox -> RabbitMQ, and replies -> next step
	rabbitmq_uri := os.Getenv("RABBIT_MQ_URI")
	exchange := os.Getenv("ORDER_SAGA_EXCHANGE")
	publisher := OutputAdapters.NewRabbitMQPublisher(rabbitmq_uri, exchange)
	outbox_relayer := OutputAdapters.NewOutboxRelayer(dbMgr, publisher, logger)
	handlingSagaReplyService := Services.NewHandlingSagaReplyService(orderDAO)
	rabbitmq_adapter := InputAdapters.NewRabbitMQAdapter(rabbitmq_uri, exchange, os.Getenv("SAGA_REPLY_QUEUE"), handlingSagaReplyService, logger)
	go outbox_relayer.Run(context.Background())
	go rabbitmq_adapter.Run(context.Background())

	port := os.Getenv("PORT")
	fmt.Printf("Server starts on port %s\n", port)
	log.Panic(http.ListenAndServe(":"+port, https_adapter.Routes()))
}
