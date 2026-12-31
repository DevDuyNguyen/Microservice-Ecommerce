package main

import (
	InputAdapters "Employee-Service/Adapters/In"
	OutputAdapters "Employee-Service/Adapters/Out"
	"Employee-Service/Application/Domain/Services"
	MyLogger "Employee-Service/helpers/Logger"
	"fmt"
	"log"
	"net/http"
	"os"

	// gRPC: bỏ comment các dòng dưới khi bật gRPC server
	// "net"
	// pb "Employee-Service/Adapters/In/EmployeeGRPC"
	// "google.golang.org/grpc"
	// "google.golang.org/grpc/reflection"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" driver
	"github.com/joho/godotenv"
)

// This main function is the CompositionRoot
func main() {
	// Load the default ".env" file from the current directory.
	if os.Getenv("IS_CONTAINERIZED") == "" {
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found")
		}
	} else {
		fmt.Println("App is started in containerized environment")
	}

	logger, err := MyLogger.New(os.Stderr, MyLogger.LevelError)
	if err != nil {
		log.Panicf("Creating logger ends with error: %v", err)
	}

	dbMgr, err := OutputAdapters.NewDatabaseManager()
	if err != nil {
		log.Panicf("Unknown error:%v", err)
	}
	if err = dbMgr.ConnectToDatabase(); err != nil {
		log.Panicf("Unknown error:%v", err)
	}

	forCRUDEmployee, err := OutputAdapters.NewEmployeeDAO(dbMgr, logger)
	if err != nil {
		log.Panicf("Unknown error:%v", err)
	}

	forCreatingNewEmployee, err := Services.NewCreatingEmployeeService(forCRUDEmployee, logger)
	if err != nil {
		log.Panicf("Unknown error:%v", err)
	}

	https_adapter, err := InputAdapters.NewHTTPSAdapter(forCreatingNewEmployee, logger)
	if err != nil {
		log.Panicf("Unknown error:%v", err)
	}

	// gRPC: bỏ comment đoạn dưới (và các import gRPC ở trên) khi bật gRPC server
	// grpc_adapter, err := InputAdapters.NewGRPCAdapter(forCreatingNewEmployee, logger)
	// if err != nil {
	// 	log.Panicf("Unknown error:%v", err)
	// }
	//
	// grpc_port := os.Getenv("GRPC_PORT")
	// listener, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%s", grpc_port))
	// if err != nil {
	// 	log.Panicf("Cannot listen on gRPC port %s: %v", grpc_port, err)
	// }
	// grpc_server := grpc.NewServer(grpc.UnaryInterceptor(grpc_adapter.RecoveryInterceptor))
	// pb.RegisterEmployeeServiceServer(grpc_server, grpc_adapter)
	// reflection.Register(grpc_server) // lets grpcurl list the services, dev only
	//
	// go func() {
	// 	fmt.Printf("gRPC server starts on port %s\n", grpc_port)
	// 	if err := grpc_server.Serve(listener); err != nil {
	// 		log.Panic(err)
	// 	}
	// }()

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
