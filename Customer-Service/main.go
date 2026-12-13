package main

import (
	OutputAdapters "Customer-Service/Adapters/Out"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

func main() {
	// Load the default ".env" file from the current directory.
    if err := godotenv.Load(); err != nil {
        log.Println("no .env file found, using existing environment variables")
    }

	raw := os.Getenv("FAILURE_THRESHOLD")
	failure_threshold, err := strconv.Atoi(raw)
	if err != nil {
		fmt.Printf("FAILURE_THRESHOLD must be an integer, got %q: %v\n", raw, err)
	}

	raw = os.Getenv("RESET_TIMEOUT")
	reset_timeout, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		fmt.Printf("RESET_TIMEOUT must be a number, got %q: %v\n", raw, err)
	}

	raw = os.Getenv("INVOCATION_TIMEOUT")
	invocation_timeout, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		fmt.Printf("INVOCATION_TIMEOUT must be a number, got %q: %v\n", raw, err)
	}

	circuit_breaker, err:=OutputAdapters.NewCircuitBreaker(
		failure_threshold,
		reset_timeout,
		invocation_timeout,
	)
	if err != nil {
		fmt.Printf("Creating Circuit Breaker ends with error: %v \n", err)
	}

	forCheckingValidPhysicalAddress,err:=OutputAdapters.NewMapboxAdapter(circuit_breaker)
	if err != nil {
		fmt.Printf("Creating Mapbox Adapter ends with error: %v \n", err)
	}

	is_valid_address, err:=forCheckingValidPhysicalAddress.IsPhysicalAddressValid("1600 Pennsylvania Avenue NW, Washington, DC 20500")
	if err != nil {
		fmt.Printf("IsPhysicalAddressValid() ends with error:%v", err)
	}
	fmt.Println(is_valid_address)
}
