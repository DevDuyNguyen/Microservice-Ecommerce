package Services

import (
	OutputAdapters "API-Gateway/Adapters/Out"
	DomainObjects "API-Gateway/Application/Domain-Objects"
	InputPorts "API-Gateway/Ports/In"
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// All responses back to the client must be json and must follow this format
type jsonResponse[T any] struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data T `json:"data,omitempty"`
}

//implement interface ForHandlingOutsideRequest (input port)
type HandleOutsideRequestService struct{
	logger MyLogger.LoggerI
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount
	circuitBreaker OutputAdapters.CircuitBreakerI
}
var _ InputPorts.ForHandlingOutsideRequest= (*HandleOutsideRequestService)(nil)


func NewHandleOutsideRequestService(
	logger MyLogger.LoggerI,
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin,
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT,
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount,
	circuitBreaker OutputAdapters.CircuitBreakerI,
) *HandleOutsideRequestService{
	if logger==nil{
		log.Panicf("Logger is not provided")
	} else if forCheckingCustomerLogin==nil{
		log.Panicf("ForCheckingCustomerLogin is not provided")
	} else if forIssueingAndVerifyingJWT==nil{
		log.Panicf("ForIssueingAndVerifyingJWT is not provided")
	} else if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	} else if circuitBreaker==nil{
		log.Panicf("CircuitBreaker is not provided")
	}

	return &HandleOutsideRequestService{
		logger: logger,
		forCheckingCustomerLogin: forCheckingCustomerLogin,
		forIssueingAndVerifyingJWT: forIssueingAndVerifyingJWT,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
		circuitBreaker: circuitBreaker,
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
func (s *HandleOutsideRequestService) ViewingCustomerAccount(customer_id int64, identity OutputPorts.Identity) (DomainObjects.FullCustomer, error){

	protected_call:=func (timeout_context context.Context) (interface{}, error){
		client := &http.Client{Timeout: 10 * time.Second}

		endpoint:=fmt.Sprintf("%s/customer/%d",os.Getenv("CUSTOMER_SERVICE"), customer_id)
		req, err := http.NewRequest(
			http.MethodGet, 
			endpoint, 
			nil,
		)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		req.Header.Set("Content-Type", "application/json")

		identity_text,err:=json.Marshal(identity)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		req.Header.Set(os.Getenv("PROPAGATED_IDENTITY_HEADER"), string(identity_text))

		resp, err := client.Do(req)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		defer resp.Body.Close()


		raw_resp,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		var json_resp jsonResponse[DomainObjects.FullCustomer]
		err=json.Unmarshal(raw_resp, &json_resp)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		if
		resp.StatusCode!=http.StatusOK || 
		json_resp.IsHasError{
			s.logger.PrintError(string(raw_resp), nil)
			if resp.StatusCode==http.StatusInternalServerError{
				return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else if resp.StatusCode==http.StatusUnauthorized{
				return DomainObjects.FullCustomer{}, InputPorts.ErrUnAuthorized
			}
		}

		return json_resp.Data, nil
	}

	customer, err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if 
		errors.Is(err,OutputPorts.ErrSomethingWentWrongInOutputPortExecution)||
		errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return DomainObjects.FullCustomer{}, InputPorts.ErrServiceIsCurrentlyUnavailable
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return customer.(DomainObjects.FullCustomer), nil
}

func (s *HandleOutsideRequestService) UpdatingCustomerAccount(customer_id int64, name string, physical_address string) (DomainObjects.FullCustomer, error){

}