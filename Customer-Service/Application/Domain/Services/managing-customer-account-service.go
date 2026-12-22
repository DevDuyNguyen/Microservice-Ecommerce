package Services

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"fmt"
	"log"
)

//implement interface ForManagingCustomerAccount (input port)

type ManagingCustonerAccountService struct{
	logger MyLogger.LoggerI
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
}

var _ InputForts.ForManagingCustomerAccount= (*ManagingCustonerAccountService)(nil)

func NewManagingCustonerAccountService(
	logger MyLogger.LoggerI,
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount,
)(*ManagingCustonerAccountService){
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}

	return &ManagingCustonerAccountService{
		logger: logger,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
	}
}

func (s *ManagingCustonerAccountService) ViewCustomerAccount(idt InputForts.Identity, target_customer_acc_id int64) (DomainObjects.Customer, error){
	if 
	idt.Role!=InputForts.Customer||
	idt.ID!=target_customer_acc_id{
		return DomainObjects.Customer{}, InputForts.ErrUnAuthorized
	}

	customer_acc,err:=s.forCRUDCustomerAccount.GetCustomerDetailByID(target_customer_acc_id)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Customer with id %d is authenticated, but their account in DB is not found", target_customer_acc_id), nil)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return customer_acc, nil
}