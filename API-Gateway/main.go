package main

import (
	InputAdapters "API-Gateway/Adapters/In"
	OutputAdapters "API-Gateway/Adapters/Out"
	"API-Gateway/Application/Services"
	MyLogger "API-Gateway/helpers/Logger"
	"fmt"
	"log"
	"os"
	"strconv"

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

	circuit_breaker, err:=OutputAdapters.NewCircuitBreaker(failure_threshold, reset_timeout, invocation_timeout)
	if err!=nil{
		log.Panicf("%v", err)
	}

	forCheckingCustomerLogin:= OutputAdapters.NewCustomerServiceAdapter(circuit_breaker, logger)
	is_login, err:=forCheckingCustomerLogin.IsCustomerLoginInformationValid("Duy1@gmail.com", "11123")
	if err!=nil{
		log.Panicf("%v", err)
	}
	fmt.Printf("is_login:%t", is_login)

	for i:=1; i>0; i-=1{
		<-end_signal_channel
	}
	err=rabbitmq_adapter.CloseRabbitMQConnection()
	if err!=nil{
		log.Fatal(err)
	}
}