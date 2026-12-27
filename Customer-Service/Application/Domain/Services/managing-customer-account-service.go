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
	forCheckingValidPhysicalAddress OutputForts.ForCheckingValidPhysicalAddress
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword
}

var _ InputForts.ForManagingCustomerAccount= (*ManagingCustonerAccountService)(nil)

func NewManagingCustonerAccountService(
	logger MyLogger.LoggerI,
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount,
	forCheckingValidPhysicalAddress OutputForts.ForCheckingValidPhysicalAddress,
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword,
)(*ManagingCustonerAccountService){
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}
	if forCheckingValidPhysicalAddress==nil{
		log.Panicf("ForCheckingValidPhysicalAddress is not provided")
	}
	if forHasingAndComparingPassword==nil{
		log.Panicf("ForHasingAndComparingPassword is not provided")
	}

	return &ManagingCustonerAccountService{
		logger: logger,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
		forCheckingValidPhysicalAddress: forCheckingValidPhysicalAddress,
		forHasingAndComparingPassword: forHasingAndComparingPassword,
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

func (s *ManagingCustonerAccountService) UpdatingCustomerAccount(idt InputForts.Identity, id int64, name string, addr string) (DomainObjects.Customer, error){
	if idt.ID!=id || idt.Role!=InputForts.Customer{
		return DomainObjects.Customer{}, InputForts.ErrUnAuthorized
	}

	if addr!=""{
		is_addr_valid, err:=s.forCheckingValidPhysicalAddress.IsPhysicalAddressValid(addr)
		if err!=nil{
			if 
			errors.Is(err, OutputForts.ErrRequestTimeOut)||
			errors.Is(err,OutputForts.ErrSomethingWentWrongInOutputPortExecution){
				return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
			} else if errors.Is(err, OutputForts.ErrCircuitBreakerIsOpened){
				return DomainObjects.Customer{}, InputForts.ErrNoMessageServiceNotAvailable
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		if !is_addr_valid{
			return DomainObjects.Customer{}, &InputForts.ValidationError{
				Field: "Physical address",
				Mess: "Invalid format",
			}
		}
	}
	
	err:=s.forCRUDCustomerAccount.UpdateNameAndAddress(id, name, addr)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	customer, err:= s.forCRUDCustomerAccount.GetCustomerDetailByID(id)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Account %d is authenticated, but not found in database", id), nil)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return customer, nil
}

func (s *ManagingCustonerAccountService) UpdateCustomerPassword(idt InputForts.Identity, id int64, old_pass string, new_pass string) (error){
	if idt.ID!=id || idt.Role!=InputForts.Customer{
		return InputForts.ErrUnAuthorized
	}

	hashed_pass,err:= s.forCRUDCustomerAccount.GetHashedCustomerPasswordByID(id)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Customer id %d is authenticated but not found in database", id), nil)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	is_matched, _:=s.forHasingAndComparingPassword.Compare(hashed_pass, old_pass)
	if !is_matched{
		return InputForts.ErrPasswordNotMatched
	}

	new_hashed_pass,_:=s.forHasingAndComparingPassword.HashPassword(new_pass)
	err=s.forCRUDCustomerAccount.UpdateCustomerPassword(id, new_hashed_pass)
	if err!=nil{
		if errors.Is(err,OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else {
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}