package Services

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	InputPorts "API-Gateway/Ports/In"
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"errors"
	"fmt"
	"log"
)

//implement interface ForHandlingOutsideRequest (input port)

type HandleOutsideRequestService struct{
	logger MyLogger.LoggerI
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount
}

func NewHandleOutsideRequestService(
	logger MyLogger.LoggerI,
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin,
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT,
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount,
) *HandleOutsideRequestService{
	if logger==nil{
		log.Panicf("Logger is not provided")
	} else if forCheckingCustomerLogin==nil{
		log.Panicf("ForCheckingCustomerLogin is not provided")
	} else if forIssueingAndVerifyingJWT==nil{
		log.Panicf("ForIssueingAndVerifyingJWT is not provided")
	} else if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}

	return &HandleOutsideRequestService{
		logger: logger,
		forCheckingCustomerLogin: forCheckingCustomerLogin,
		forIssueingAndVerifyingJWT: forIssueingAndVerifyingJWT,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
	}
}


func (s *HandleOutsideRequestService) CustomerLogin(email string, password string)(string, error){
	is_login_valid, customer_id, err:= s.forCheckingCustomerLogin.IsCustomerLoginInformationValid(email, password)
	if err!=nil{
		if 
		errors.Is(err, OutputPorts.ErrRequestTimeOut)||
		errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return "", InputPorts.ErrServiceIsCurrentlyUnavailable
		} else if 
		errors.Is(err, OutputPorts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputPorts.ErrAccountStateIsNotActive){
			return "", InputPorts.ErrIncorrectLogin
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	if !is_login_valid{
		return "", InputPorts.ErrIncorrectLogin
	}

	signed_jwt, _:=s.forIssueingAndVerifyingJWT.Issue(OutputPorts.Identity{
		ID: customer_id,
		Role: OutputPorts.Customer,
	})
	
	return signed_jwt, nil
}

func (s *HandleOutsideRequestService) CheckJWTLoginToken(signed_jwt string) (OutputPorts.Identity, error){
	identity,err:=s.forIssueingAndVerifyingJWT.Verify(signed_jwt)
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrInvalidJWTLoginToken){
			return OutputPorts.Identity{}, err
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return OutputPorts.Identity{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknow error: %v", err)
		}
	}

	customer_info,err:=s.forCRUDCustomerAccount.GetCustomerByID(identity.ID)
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Customer with id %d is authenticated, but their account in DB is not found", identity.ID), nil)
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return OutputPorts.Identity{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	if customer_info.Status!=DomainObjects.Active || identity.JWTIssueAt.Before(customer_info.LastPasswordUpdate) {
		return OutputPorts.Identity{}, OutputPorts.ErrInvalidJWTLoginToken	
	}

	return identity, nil
}