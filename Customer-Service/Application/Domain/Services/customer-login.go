package Services

import (
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"log"
)

type CustomerLoginService struct {
	logger MyLogger.LoggerI
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
}

func NewCustomerLoginService(
	logger MyLogger.LoggerI,
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword,
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount,
) (*CustomerLoginService){
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forHasingAndComparingPassword==nil{
		log.Panicf("ForHasingAndComparingPassword is not provided")
	} 
	if forCRUDCustomerAccount==nil{
		log.Panicf("forCRUDCustomerAccount is not provided")
	}

	return &CustomerLoginService{
		logger: logger,
		forHasingAndComparingPassword: forHasingAndComparingPassword,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
	}
}

func (s *CustomerLoginService) CheckLogin(email string, password string) (bool, error){
	is_active,err:=s.forCRUDCustomerAccount.IsCustomerActive(email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			return false, err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, InputForts.ErrSomethingWentWrongInInPutPortExecution
		}
	}

	if !is_active{
		return false, InputForts.ErrAccountStateIsNotActive
	}

	hashed_password,err:= s.forCRUDCustomerAccount.GetCustomerPasswordByEmail(email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			return false, err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	is_matched, err:=s.forHasingAndComparingPassword.Compare(hashed_password, password)
	if err!=nil{
		s.logger.PrintError(err.Error(), map[string]string{"location":"CustomerLoginService.CheckLogin()"})
		return false, InputForts.ErrSomethingWentWrongInInPutPortExecution
	}
	
	return is_matched, nil
}