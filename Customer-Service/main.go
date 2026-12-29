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

//[NOT DONE: not master dependency injection, read the theory first]
// This main function is already considered as a CompositionRoot, so I will not write a dedicated CompositionRoot anymore
func main() {
	// Load the default ".env" file from the current directory.
	if os.Getenv("IS_CONTAINERIZED")==""{
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found, using existing environment variables")
		}
	} else{
		fmt.Println("App is started in containerized environment")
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

	forCustomerLogin:=Services.NewCustomerLoginService(logger, forHasingAndComparingPassword, forCRUDCustomerAccount)

	https_adapter, err:=InputAdapters.NewHTTPSAdapter(forCreatingNewCustomerAccount, logger, forCustomerLogin)
	if err!=nil{
		log.Panicf("Unknown error:%v", err)
	}

	port:=os.Getenv("PORT")

	tls_config, err := InputAdapters.NewServerTLSConfig(
		os.Getenv("TLS_CERT_FILE"),
		os.Getenv("TLS_KEY_FILE"),
		os.Getenv("TLS_CA_FILE"),
	)

	if err != nil {
		log.Panicf("cannot set up mTLS: %v",err)
	}

	internal_server := &http.Server{
		Addr: fmt.Sprintf("0.0.0.0:%s",os.Getenv("INTERNAL_PORT")),
		Handler: https_adapter.InternalRoutes(),
		TLSConfig: tls_config,
	}

	go func(){
		log.Panic(internal_server.ListenAndServeTLS("",""))
	}()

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
