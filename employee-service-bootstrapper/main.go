package main

import (
	InputAdapters "employee-service-bootstrapper/Adapters/In"
	OutputAdapters "employee-service-bootstrapper/Adapters/Out"
	"employee-service-bootstrapper/Application/Domain/Services"
	InputPorts "employee-service-bootstrapper/Application/Ports/In"
	OutputPorts "employee-service-bootstrapper/Application/Ports/Out"
	MyLogger "employee-service-bootstrapper/helpers/Logger"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	//only for debugging, comment it after debugging
	os.Args = []string{"employee-service-bootstrap", "admin", "remove", "--username", "duy1"}

	// Load the default ".env" file from the current directory.
	if os.Getenv("IS_CONTAINERIZED")==""{
		if err := godotenv.Load(); err != nil {
			log.Panicf("no .env file found, using existing environment variables")
		}
	} else{
		fmt.Println("App is started in containerized environment")
	}

	logger,err:= MyLogger.New(os.Stderr, MyLogger.LevelError)
	if err!=nil{
		log.Panicf("%v", err)
	}

	dbMgr, _:=OutputAdapters.NewDatabaseManager()
	err=dbMgr.ConnectToDatabase()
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
	
	var forCRUDBootstrapAdmin OutputPorts.ForCRUDBootstrapAdmin=OutputAdapters.NewBootstrapAdminDAO(dbMgr, logger)
	var forManagingBootstrapAdmin InputPorts.ForManagingBootstrapAdmin= Services.NewManageBootstrapAdminService(
		logger,
		forCRUDBootstrapAdmin,
		forHasingAndComparingPassword,

	)

	cli_adapter:=InputAdapters.NewCLIAdapter(logger, forManagingBootstrapAdmin)

	err=cli_adapter.Handle(os.Args[1:])
	if err!=nil{
		log.Print(err.Error())
	}
}