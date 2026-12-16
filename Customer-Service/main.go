package main

import (
	InputAdapters "Customer-Service/Adapters/In"
	OutputAdapters "Customer-Service/Adapters/Out"
	"Customer-Service/Application/Domain/Services"
	MyLogger "Customer-Service/helpers/Logger"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

func main() {
	// Load the default ".env" file from the current directory.
    if err := godotenv.Load(); err != nil {
        log.Panicf("no .env file found, using existing environment variables")
    }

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

	circuit_breaker, err:=OutputAdapters.NewCircuitBreaker(
		failure_threshold,
		reset_timeout,
		invocation_timeout,
	)
	if err != nil {
		log.Panicf("Creating Circuit Breaker ends with error: %v \n", err)
	}

	logger,err:= MyLogger.New(os.Stderr, MyLogger.LevelError)

	forCheckingValidPhysicalAddress,err:=OutputAdapters.NewMapboxAdapter(circuit_breaker, logger)
	if err != nil {
		log.Panicf("Creating Mapbox Adapter ends with error: %v \n", err)
	}

	dbMgr, err:=OutputAdapters.NewDatabaseManager()
	err=dbMgr.ConnectToDatabase()
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}
	
	forCRUDCustomerAccount, err:=OutputAdapters.NewCustomerDAO(dbMgr, logger)
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}

	hashing_cost,err:=strconv.Atoi(os.Getenv("PASSWORD_HASHING_COST"))
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}
	
	forHasingAndComparingPassword,err:=OutputAdapters.NewPasswordHasherAdapter(hashing_cost, logger)
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}

	forGeneratingAndComparingHashedToken,err:=OutputAdapters.NewHashedTokenGeneratorComparer(logger)
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}

	forCreatingNewCustomerAccount,err:=Services.NewCreatingCustomerAccountService(
		forCRUDCustomerAccount, 
		forHasingAndComparingPassword,
		forCheckingValidPhysicalAddress,
		forGeneratingAndComparingHashedToken,
		logger,
	)

	https_adapter, err:=InputAdapters.NewHTTPSAdapter(forCreatingNewCustomerAccount, logger)
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}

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

	// err=forCreatingNewCustomerAccount.CustomerRegistration(DomainObjects.Customer{
	// 	Name:"Duy Nguyen",
	// 	Email: "Kduy9180@gmail.com",
	// 	PhoneNumber: "0454128401",
	// 	Password: "111",
	// 	ConfirmPassword: "111",
	// 	PhysicalAddress: "2 Lincoln Memorial Cir NW, Washington, District of Columbia 20024, United States",
	// })
	// if err!=nil{
	// 	log.Println(err)
	// } else{
	// 	log.Println("Customer registration succeed")
	// }

}
