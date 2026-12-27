package main

import (
	InputAdapters "API-Gateway/Adapters/In"
	OutputAdapters "API-Gateway/Adapters/Out"
	"API-Gateway/Application/Services"
	MyLogger "API-Gateway/helpers/Logger"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver

	"github.com/joho/godotenv"
)

func main() {
	log.Print(os.Getenv("CHECK_CUSTOMER_LOGIN_ENDPOINT"))
	log.Print(os.Getenv("CUSTOMER_SERVICE"))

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

	raw := os.Getenv("FAILURE_THRESHOLD")
	failure_threshold, err := strconv.Atoi(raw)
	if err != nil {
		log.Panicf("FAILURE_THRESHOLD must be an integer, got %q: %v\n", raw, err)
	}

	raw = os.Getenv("RESET_TIMEOUT")
	reset_timeout, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		log.Panicf("RESET_TIMEOUT must be a number, got %q: %v\n", raw, err)
	}

	raw = os.Getenv("INVOCATION_TIMEOUT")
	invocation_timeout, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		log.Panicf("INVOCATION_TIMEOUT must be a number, got %q: %v\n", raw, err)
	}

	customer_service_circuit_breaker, err:=OutputAdapters.NewCircuitBreaker(failure_threshold, reset_timeout, invocation_timeout)
	if err!=nil{
		log.Panicf("%v", err)
	}

	forCheckingCustomerLogin:= OutputAdapters.NewCustomerServiceAdapter(customer_service_circuit_breaker, logger)

	jwt_ttl_raw,err:=strconv.Atoi(os.Getenv("JWT_TTL"))
	if err!=nil{
		log.Panicf("%v", err)
	}
	jwt_ttl:=time.Duration(jwt_ttl_raw)*time.Hour

	forIssueingAndVerifyingJWT, err:= OutputAdapters.NewJWTIssuerAndVerifier([]byte(os.Getenv("JWT_SECRET")), jwt_ttl, logger)
	if err!=nil{
		log.Panicf("%v", err)
	}

	
	
	forHandlingCustomerServiceRequest:=Services.NewHandleCustomerServiceRequestService(
		logger,
		forCheckingCustomerLogin,
		forIssueingAndVerifyingJWT,
		forCRUDCustomerAccount,
		customer_service_circuit_breaker,
	)

	https_adapter:=InputAdapters.NewNewHTTPSAdapter(
		logger,
		forHandlingCustomerServiceRequest,
	)

	port:=os.Getenv("PORT")

	server := &http.Server{
		Addr: fmt.Sprintf("0.0.0.0:%s",port),
		Handler: https_adapter.Routes(),
	}

	fmt.Printf("Server starts on port %s", port)
	err=server.ListenAndServe()
	if err!=nil{
		log.Panic(err)
	}

}