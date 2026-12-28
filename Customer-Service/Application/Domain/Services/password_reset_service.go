package Services

import (
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

//implement interface ForResettingCustomerAccountPassword (input port)
type PasswordResetService struct{
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken
	logger MyLogger.LoggerI
}

var _ InputForts.ForResettingCustomerAccountPassword= (*PasswordResetService)(nil)

func NewPasswordResetService(
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount,
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken,
	logger MyLogger.LoggerI,
) *PasswordResetService{
	if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}
	if forGeneratingAndComparingHashedToken==nil{
		log.Panicf("ForGeneratingAndComparingHashedToken is not provided")
	}
	if logger==nil{
		log.Panicf("Logger is not provided")
	}

	return &PasswordResetService{
		forCRUDCustomerAccount: forCRUDCustomerAccount,
		forGeneratingAndComparingHashedToken: forGeneratingAndComparingHashedToken,
		logger: logger,
	}
}

func (s *PasswordResetService) CreatePasswordResetTokenAndEmailNotification(cust_email string) error{
	is_valid_account,err:=s.forCRUDCustomerAccount.IsCustomerActive(cust_email)
	if err!=nil{
		if errors.Is(err,OutputForts.ErrNoMatchingCustomerAccount){
			return err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	if !is_valid_account{
		return InputForts.ErrAccountStateIsNotActive
	}

	ttl, err:=strconv.Atoi(os.Getenv("PASSWORD_RESET_TOKEN_TIME_TO_LIVE"))
	if err!=nil{
		s.logger.PrintError(err.Error(), nil)
		return InputForts.ErrSomethingWentWrongInInPutPortExecution
	}

	customer_detail,err:=s.forCRUDCustomerAccount.GetCustomerDetailByEmail(cust_email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Customer email %s have just been checked for active status, but now database can't find it", cust_email), nil)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown erro: %v", err)
		}
	}

	token, _:=s.forGeneratingAndComparingHashedToken.GenerateHashedToken(time.Duration(ttl)*time.Hour)
	
	err=s.forCRUDCustomerAccount.CreatePasswordResetToken(customer_detail.ID, cust_email, token)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}