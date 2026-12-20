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

var _ InputForts.ForCustomerLogin = (*CustomerLoginService)(nil)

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

func (s *CustomerLoginService) CheckLogin(email string, password string) (bool, int64, error){
	is_active,err:=s.forCRUDCustomerAccount.IsCustomerActive(email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			return false, -1, err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, -1, InputForts.ErrSomethingWentWrongInInPutPortExecution
		}
	}

	if !is_active{
		return false, -1, InputForts.ErrAccountStateIsNotActive
	}

	hashed_password,err:= s.forCRUDCustomerAccount.GetCustomerPasswordByEmail(email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			return false, -1, err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, -1, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	is_matched, err:=s.forHasingAndComparingPassword.Compare(hashed_password, password)
	if err!=nil{
		s.logger.PrintError(err.Error(), map[string]string{"location":"CustomerLoginService.CheckLogin()"})
		return false, -1, InputForts.ErrSomethingWentWrongInInPutPortExecution
	}
	
	customer_detail, err:=s.forCRUDCustomerAccount.GetCustomerDetailByEmail(email)
	if err!=nil{
		s.logger.PrintError(err.Error(), map[string]string{"location":"CustomerLoginService.CheckLogin()"})
		return false, -1, InputForts.ErrSomethingWentWrongInInPutPortExecution
	}

	return is_matched, customer_detail.ID, nil
}