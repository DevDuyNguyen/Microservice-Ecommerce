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
	"strconv"
	"strings"
	"time"
)

// All responses back to the client must be json and must follow this format
type jsonResponse[T any] struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data T `json:"data,omitempty"`
}

//implement interface ForHandlingCustomerServiceRequest (input port)
type HandleCustomerServiceRequestService struct{
	logger MyLogger.LoggerI
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount
	circuitBreaker OutputAdapters.CircuitBreakerI
}
var _ InputPorts.ForHandlingCustomerServiceRequest= (*HandleCustomerServiceRequestService)(nil)


func NewHandleCustomerServiceRequestService(
	logger MyLogger.LoggerI,
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin,
	forIssueingAndVerifyingJWT OutputPorts.ForIssueingAndVerifyingJWT,
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount,
	circuitBreaker OutputAdapters.CircuitBreakerI,
) *HandleCustomerServiceRequestService{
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

	return &HandleCustomerServiceRequestService{
		logger: logger,
		forCheckingCustomerLogin: forCheckingCustomerLogin,
		forIssueingAndVerifyingJWT: forIssueingAndVerifyingJWT,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
		circuitBreaker: circuitBreaker,
	}
}

func (s *HandleCustomerServiceRequestService) sendRequest(http_medthod string, endpoint string, body io.Reader, headers http.Header) (*http.Response, error){
	req_timeout, err:=strconv.Atoi(os.Getenv("REQUEST_TIMEOUT"))
	client := &http.Client{Timeout: time.Duration(req_timeout) * time.Second}
	req, err := http.NewRequest(
		http_medthod, 
		endpoint, 
		body,
	)
	if err != nil {
		s.logger.PrintError(err.Error(), nil)
		return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	for key,values:= range headers{
		for _,value:=range values{
			req.Header.Set(key, value)
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		s.logger.PrintError(err.Error(), nil)
		return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	return resp, nil
}

func (s *HandleCustomerServiceRequestService) CustomerLogin(email string, password string)(string, error){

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

func (s *HandleCustomerServiceRequestService) CheckJWTLoginToken(signed_jwt string) (OutputPorts.Identity, error){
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
			s.logger.PrintError(fmt.Sprintf("Customer with id %d is authenticated, but their account in DB is not found", identity.ID), nil)
			return OutputPorts.Identity{}, OutputPorts.ErrInvalidJWTLoginToken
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
func (s *HandleCustomerServiceRequestService) ViewingCustomerAccount(customer_id int64, identity OutputPorts.Identity) (DomainObjects.FullCustomer, error){

	protected_call:=func (timeout_context context.Context) (interface{}, error){

		endpoint:=fmt.Sprintf("%s/customer/%d",os.Getenv("CUSTOMER_SERVICE"), customer_id)
		identity_text,err:=json.Marshal(identity)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		headers:= http.Header{
			"Content-Type":[]string{"application/json"},
			os.Getenv("PROPAGATED_IDENTITY_HEADER"):[]string{string(identity_text)},
		}

		resp, err:=s.sendRequest(http.MethodGet, endpoint, nil, headers)
		if err!=nil{
			if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
				return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		defer resp.Body.Close()

		raw_resp_body,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		var json_resp_body jsonResponse[DomainObjects.FullCustomer]
		err=json.Unmarshal(raw_resp_body, &json_resp_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		if resp.StatusCode!=http.StatusOK || 
		json_resp_body.IsHasError{
			s.logger.PrintError(string(raw_resp_body), nil)
			if resp.StatusCode==http.StatusInternalServerError{
				return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else if resp.StatusCode==http.StatusUnauthorized{
				return DomainObjects.FullCustomer{}, InputPorts.ErrUnAuthorized
			}
		}

		return json_resp_body.Data, nil
	}

	customer, err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if 
		errors.Is(err,OutputPorts.ErrSomethingWentWrongInOutputPortExecution)||
		errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return DomainObjects.FullCustomer{}, InputPorts.ErrServiceIsCurrentlyUnavailable
		} else if errors.Is(err, InputPorts.ErrUnAuthorized){
			return DomainObjects.FullCustomer{}, err
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return customer.(DomainObjects.FullCustomer), nil
}

func (s *HandleCustomerServiceRequestService) UpdatingCustomerAccount(identity OutputPorts.Identity, customer_id int64, name string, physical_address string) (DomainObjects.FullCustomer, error){
	protected_call:=func (timeout_context context.Context) (interface{}, error){
		endpoint:=fmt.Sprintf("%s/customer/%d",os.Getenv("CUSTOMER_SERVICE"), customer_id)
		identity_text,err:=json.Marshal(identity)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		headers:= http.Header{
			"Content-Type":[]string{"application/json"},
			os.Getenv("PROPAGATED_IDENTITY_HEADER"):[]string{string(identity_text)},
		}

		json_req_body:=struct{
			Name string `json:"name"`
			PhysicalAddress string `json:"physical_address"`
		}{
			Name: name,
			PhysicalAddress: physical_address,
		}
		text_req_body,err:=json.Marshal(json_req_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		resp, err:=s.sendRequest(
			http.MethodPatch,
			endpoint,
			strings.NewReader(string(text_req_body)),
			headers,
		)
		if err!=nil{
			if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
				return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		defer resp.Body.Close()

		raw_resp_body,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}


		if resp.StatusCode!=http.StatusOK{
			if resp.StatusCode==http.StatusInternalServerError{
				return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else if resp.StatusCode==http.StatusServiceUnavailable{
				return DomainObjects.FullCustomer{}, InputPorts.ErrServiceIsCurrentlyUnavailable
			} else if resp.StatusCode==http.StatusBadRequest{
				var json_resp_body jsonResponse[any]
				err=json.Unmarshal(raw_resp_body, &json_resp_body)
				if err != nil {
					s.logger.PrintError(err.Error(), nil)
					return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
				}
				return DomainObjects.FullCustomer{}, &InputPorts.ErrBadRequest{Mess:json_resp_body.Message}
			} else{
				log.Panicf("Unknown http error response: %s", raw_resp_body)
			}
		}

		var json_resp_body jsonResponse[DomainObjects.FullCustomer]
		err=json.Unmarshal(raw_resp_body, &json_resp_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		return json_resp_body.Data, nil
	}

	res,err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if 
		errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution)||
		errors.Is(err, InputPorts.ErrServiceIsCurrentlyUnavailable)||
		errors.As(err, new(*InputPorts.ErrBadRequest)){
			return DomainObjects.FullCustomer{}, err
		} else if errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return DomainObjects.FullCustomer{}, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return DomainObjects.FullCustomer{}, InputPorts.ErrServiceIsCurrentlyUnavailable
		} else{
			log.Panicf("Unknown err: %v", err)
		}
	}

	return res.(DomainObjects.FullCustomer), nil

}
func (s *HandleCustomerServiceRequestService) UpdateCustomerPassword(identity OutputPorts.Identity, customer_id int64, old_pass string, new_pass string) (string,error){
	protected_call:=func (timeout_context context.Context) (interface{}, error){
		endpoint:=fmt.Sprintf("%s/customer/password/%d",os.Getenv("CUSTOMER_SERVICE"), customer_id)
		identity_text,err:=json.Marshal(identity)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		headers:= http.Header{
			"Content-Type":[]string{"application/json"},
			os.Getenv("PROPAGATED_IDENTITY_HEADER"):[]string{string(identity_text)},
		}

		json_req_body:=struct{
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
		}{
			OldPassword: old_pass,
			NewPassword: new_pass,
		}
		text_req_body,err:=json.Marshal(json_req_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		resp, err:=s.sendRequest(
			http.MethodPatch, 
			endpoint, 
			strings.NewReader(string(text_req_body)), 
			headers,
		)
		if err!=nil{
			if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
				return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		defer resp.Body.Close()

		raw_resp_body,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		if resp.StatusCode!=http.StatusOK{
			if resp.StatusCode==http.StatusBadRequest{
				var json_resp_body jsonResponse[any]
				err=json.Unmarshal(raw_resp_body, &json_resp_body)
				if err != nil {
					s.logger.PrintError(err.Error(), nil)
					return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
				}
				return nil, &InputPorts.ErrBadRequest{Mess: json_resp_body.Message}
			} else if resp.StatusCode==http.StatusInternalServerError{
				return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else if resp.StatusCode==http.StatusUnauthorized{
				return nil, InputPorts.ErrUnAuthorized
			}
		}

		var json_resp_body jsonResponse[DomainObjects.FullCustomer]
		err=json.Unmarshal(raw_resp_body, &json_resp_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return DomainObjects.FullCustomer{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		return json_resp_body.Message, nil
	}

	res,err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if 
		errors.As(err, new(*InputPorts.ErrBadRequest))||
		errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution)||
		errors.Is(err, InputPorts.ErrUnAuthorized){
			return "", err
		} else if errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return "", InputPorts.ErrServiceIsCurrentlyUnavailable
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return res.(string), nil
}
func (s *HandleCustomerServiceRequestService) ResetPassword(customer_id int64, new_password string, confirmed_password string, reset_token string) (string, error){
	protected_call:=func (timeout_context context.Context) (interface{}, error){
		endpoint:=fmt.Sprintf("%s/reset-password",os.Getenv("CUSTOMER_SERVICE"))
		headers:= http.Header{
			"Content-Type":[]string{"application/json"},
		}

		json_req_body:=struct{
			CustomerID int64 `json:"customer_id"`
			NewPassword string `json:"new_password"`
			ConfirmedPassword string `json:"confirmed_password"`
			ResetToken string `json:"reset_token"`
		}{
			CustomerID: customer_id,
			NewPassword: new_password,
			ConfirmedPassword: confirmed_password,
			ResetToken: reset_token,
		}
		text_req_body,err:=json.Marshal(json_req_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		resp, err:=s.sendRequest(
			http.MethodPost,
			endpoint,
			strings.NewReader(string(text_req_body)),
			headers,
		)
		if err!=nil{
			if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
				return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		defer resp.Body.Close()

		raw_resp_body,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}

		if resp.StatusCode!=http.StatusOK && resp.StatusCode!=http.StatusBadRequest{
			s.logger.PrintError(string(raw_resp_body), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}

		var json_resp_body jsonResponse[any]
		err=json.Unmarshal(raw_resp_body, &json_resp_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}

		if resp.StatusCode==http.StatusBadRequest{
			return nil, &InputPorts.ErrBadRequest{Mess: json_resp_body.Message}
		}

		return json_resp_body.Message, nil
	}

	res,err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if
		errors.As(err, new(*InputPorts.ErrBadRequest))||
		errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			return "", err
		} else if errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return "", InputPorts.ErrServiceIsCurrentlyUnavailable
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return res.(string), nil
}
func (s *HandleCustomerServiceRequestService) ForgotPassword(email string) (string, error){
	protected_call:=func (timeout_context context.Context) (interface{}, error){
		endpoint:=fmt.Sprintf("%s/forgot-password",os.Getenv("CUSTOMER_SERVICE"))
		headers:= http.Header{
			"Content-Type":[]string{"application/json"},
		}

		json_req_body:=struct{
			Email string `json:"email"`
		}{
			Email: email,
		}
		text_req_body,err:=json.Marshal(json_req_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		resp, err:=s.sendRequest(
			http.MethodPost,
			endpoint,
			strings.NewReader(string(text_req_body)),
			headers,
		)
		if err!=nil{
			if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
				return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
		defer resp.Body.Close()

		raw_resp_body,err:=io.ReadAll(resp.Body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}

		if resp.StatusCode==http.StatusBadRequest{
			var json_resp_body jsonResponse[any]
			err=json.Unmarshal(raw_resp_body, &json_resp_body)
			if err != nil {
				s.logger.PrintError(err.Error(), nil)
				return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
			}
			return nil, &InputPorts.ErrBadRequest{Mess: json_resp_body.Message}
		} else if resp.StatusCode!=http.StatusOK{
			s.logger.PrintError(string(raw_resp_body), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}

		var json_resp_body jsonResponse[any]
		err=json.Unmarshal(raw_resp_body, &json_resp_body)
		if err != nil {
			s.logger.PrintError(err.Error(), nil)
			return nil, InputPorts.ErrSomethingWentWrongInInPutPortExecution
		}


		return json_resp_body.Message, nil
	}

	res,err:=s.circuitBreaker.Call(protected_call)
	if err!=nil{
		if
		errors.As(err, new(*InputPorts.ErrBadRequest))||
		errors.Is(err, InputPorts.ErrSomethingWentWrongInInPutPortExecution){
			return "", err
		} else if errors.Is(err, OutputPorts.ErrRequestTimeOut){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else if errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened){
			return "", InputPorts.ErrServiceIsCurrentlyUnavailable
		} else if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return "", InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return res.(string), nil
}