package OutputAdapters

import (
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

// All responses back to the client must be json and must follow this format
type jsonResponse struct{
	IsHasError bool `json:"is_has_error"`
	Message string `json:"message"`
	Data map[string]string `json:"data,omitempty"`
}

// implement interface ForCheckingCustomerLogin (output port For Checking Customer Login)
type CustomerServiceAdapter struct {
	circuitBreaker CircuitBreakerI
	logger MyLogger.LoggerI
}
var _ OutputPorts.ForCheckingCustomerLogin= (*CustomerServiceAdapter)(nil)

func NewCustomerServiceAdapter(circuitBreaker CircuitBreakerI, logger MyLogger.LoggerI) (*CustomerServiceAdapter){
	if circuitBreaker==nil{
		log.Panicf("Circuit Breaker is not provided")
	}
	if logger==nil{
		log.Panicf("Logger is not provided")
	}

	return &CustomerServiceAdapter{
		circuitBreaker: circuitBreaker,
		logger: logger,
	}
}

func (a *CustomerServiceAdapter) IsCustomerLoginInformationValid(email string, password string) (bool, int64, error){
	check_customer_login_endpoint:=os.Getenv("CHECK_CUSTOMER_LOGIN_ENDPOINT")
	login_info:=fmt.Sprintf(`{
	"email":"%s",
	"password":"%s"
	}
	`, email, password)
	
	protected_call:=func(timeout_context context.Context)(interface{}, error){
		client := &http.Client{
			Timeout: time.Second*10,
		}
		req,err:= http.NewRequestWithContext(timeout_context,"POST", check_customer_login_endpoint, bytes.NewReader([]byte(login_info)))
		if err!=nil{
			a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerServiceAdapter.IsPhysicalAddressValid() -> protected_call -> http.NewRequestWithContext()"})
			return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		req.Header.Set("Content-Type","application/json")

		resp, err := client.Do(req)
		if err != nil {
			a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerServiceAdapter.IsCustomerLoginInformationValid()->protected_call-> client.Do()"})
			return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err!=nil{
			a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerServiceAdapter.IsCustomerLoginInformationValid()->protected_call()"})
			return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}
		var customer_service_resp jsonResponse
		err=json.Unmarshal(body, &customer_service_resp)
		if err!=nil{
			a.logger.PrintError(err.Error(), map[string]string{"location":"CustomerServiceAdapter.IsCustomerLoginInformationValid()->protected_call()"})
			return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
		}

		if resp.StatusCode != http.StatusOK && customer_service_resp.IsHasError{
			if customer_service_resp.Message=="No customer account matching"{
				return false, OutputPorts.ErrNoMatchingCustomerAccount
			} else if resp.StatusCode==http.StatusBadRequest{
				return false, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
			} else if customer_service_resp.Message=="Cusomter account is not active"{
				return false, OutputPorts.ErrAccountStateIsNotActive
			} else{
				log.Panicf("Unknown error response from customer service: %s", string(body))
			}
		}

		return customer_service_resp, nil	
	}

	tmp, err:=a.circuitBreaker.Call(protected_call)
	if err!=nil{
		if 
		errors.Is(err, OutputPorts.ErrRequestTimeOut)||
		errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened)||
		errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution)||
		errors.Is(err, OutputPorts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputPorts.ErrAccountStateIsNotActive){
			return false, -1, err
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	res:=tmp.(jsonResponse)
	customer_id, err:=strconv.Atoi(res.Data["customer_id"])
	if err!=nil{
		a.logger.PrintError(err.Error(), nil)
		return false, -1, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
	}

	if res.Data["is_matched"]=="Matched"{
		return true, int64(customer_id), nil
	} else{
		return false, -1, nil
	}	

}