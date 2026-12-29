package main

import (
	InputAdapters "API-GateWay-v2/Adapters/In"
	OutputAdapters "API-GateWay-v2/Adapters/Out"
	"API-GateWay-v2/Application/Services"
	MyLogger "API-GateWay-v2/Helpers/Logger"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

// This main function is the CompositionRoot
func main() {
	// 1. config
	if os.Getenv("IS_CONTAINERIZED") == "" {
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found")
		}
	} else {
		fmt.Println("App is started in containerized environment")
	}

	// 2. logger and database
	logger, err := MyLogger.New(os.Stderr, MyLogger.LevelError)
	if err != nil {
		log.Panicf("Creating logger ends with error: %v", err)
	}
	dbMgr, err := OutputAdapters.NewDatabaseManager()
	if err != nil {
		log.Panicf("%v", err)
	}
	if err = dbMgr.ConnectToDatabase(); err != nil {
		log.Panicf("%v", err)
	}

	// 3. customer events from RabbitMQ
	forCRUDCustomerAccount, err := OutputAdapters.NewCustomerDAO(dbMgr, logger)
	if err != nil {
		log.Panicf("%v", err)
	}
	forUpdatingCustomerInfo := Services.NewHandleCustomerUpdateEventService(logger, forCRUDCustomerAccount)
	rabbitmq_adapter := InputAdapters.NewRabbitMQAdapter(logger, forUpdatingCustomerInfo)
	end_signal_channel := make(chan int)
	go rabbitmq_adapter.HandlingCustomerAccountUpdateEvents(end_signal_channel)

	// 4. circuit breaker
	failure_threshold, err := strconv.Atoi(os.Getenv("FAILURE_THRESHOLD"))
	if err != nil {
		log.Panicf("FAILURE_THRESHOLD must be an integer: %v", err)
	}
	reset_timeout, err := strconv.ParseFloat(os.Getenv("RESET_TIMEOUT"), 64)
	if err != nil {
		log.Panicf("RESET_TIMEOUT must be a number: %v", err)
	}
	invocation_timeout, err := strconv.ParseFloat(os.Getenv("INVOCATION_TIMEOUT"), 64)
	if err != nil {
		log.Panicf("INVOCATION_TIMEOUT must be a number: %v", err)
	}
	circuit_breaker := OutputAdapters.NewCircuitBreaker(
		failure_threshold,
		time.Duration(reset_timeout*float64(time.Second)),
		time.Duration(invocation_timeout*float64(time.Second)),
	)

	// 5. mTLS client, used to call Customer Service
	mtls_client, err := OutputAdapters.NewMTLSClient(
		os.Getenv("TLS_CERT_FILE"),
		os.Getenv("TLS_KEY_FILE"),
		os.Getenv("TLS_CA_FILE"),
	)
	if err != nil {
		log.Panicf("Cannot set up mTLS: %v", err)
	}
	forCheckingCustomerLogin := OutputAdapters.NewCustomerServiceAdapter(circuit_breaker, logger, mtls_client)

	// 6. JWT
	jwt_ttl, err := strconv.Atoi(os.Getenv("JWT_TTL")) // in hours
	if err != nil {
		log.Panicf("JWT_TTL must be an integer: %v", err)
	}
	forIssueingAndVerifyingJWT, err := OutputAdapters.NewJWTIssuerAndVerifier(
		[]byte(os.Getenv("JWT_SECRET")), time.Duration(jwt_ttl)*time.Hour, logger)
	if err != nil {
		log.Panicf("%v", err)
	}

	// 7. service and HTTP server
	forHandlingOutsideRequest := Services.NewHandleOutsideRequestService(
		logger, forCheckingCustomerLogin, forIssueingAndVerifyingJWT)
	https_adapter := InputAdapters.NewHTTPSAdapter(logger, forHandlingOutsideRequest)

	port := os.Getenv("PORT")
	server := &http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%s", port),
		Handler: https_adapter.Routes(),
	}
	fmt.Printf("Server starts on port %s\n", port)
	if err = server.ListenAndServe(); err != nil {
		log.Panic(err)
	}
}