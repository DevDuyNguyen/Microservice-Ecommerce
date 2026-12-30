package main

import (
	InputAdapters "Payment-Service/Adapters/In"
	OutputAdapters "Payment-Service/Adapters/Out"
	Services "Payment-Service/Application/Domain/Services"
	MyLogger "Payment-Service/helpers/Logger"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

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

	max_amount, err := strconv.ParseInt(os.Getenv("PAYMENT_MAX_AMOUNT"), 10, 64)
	if err != nil {
		log.Panicf("PAYMENT_MAX_AMOUNT must be an integer: %v", err)
	}

	rabbitmq_uri := os.Getenv("RABBIT_MQ_URI")
	exchange := os.Getenv("ORDER_SAGA_EXCHANGE")

	paymentDAO := OutputAdapters.NewPaymentDAO(dbMgr, logger)
	chargingPaymentService := Services.NewChargingPaymentService(paymentDAO, max_amount)
	publisher := OutputAdapters.NewRabbitMQPublisher(rabbitmq_uri, exchange)
	outbox_relayer := OutputAdapters.NewOutboxRelayer(dbMgr, publisher, logger)
	rabbitmq_adapter := InputAdapters.NewRabbitMQAdapter(rabbitmq_uri, exchange, os.Getenv("PAYMENT_COMMAND_QUEUE"), chargingPaymentService, logger)

	fmt.Println("Payment Service starts")
	go outbox_relayer.Run(context.Background())
	rabbitmq_adapter.Run(context.Background())
}
