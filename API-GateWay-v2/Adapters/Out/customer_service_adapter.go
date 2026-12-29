package OutputAdapters

import (
	OutputPorts "API-GateWay-v2/Ports/Out"
	MyLogger "API-GateWay-v2/Helpers/Logger"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
)

var _ OutputPorts.ForCheckingCustomerLogin = (*CustomerServiceAdapter)(nil)

type CustomerServiceAdapter struct {
	circuitBreaker CircuitBreakerI
	logger         MyLogger.LoggerI
	client         *http.Client // mTLS client
}

type loginRequest struct {
	Email string `json:"email"`
	Password string `json:"password"`
}

type checkLoginResponse struct {
	IsHasError bool   `json:"is_has_error"`
	Message    string `json:"message"`
	Data       struct {
		IsMatched  bool  `json:"is_matched"`
		CustomerID int64 `json:"customer_id"`
	} `json:"data"`
}

func (a *CustomerServiceAdapter) IsCustomerLoginInformationValid(email string,password string)(bool,int64,error){
	body,err := json.Marshal(loginRequest{Email: email,Password: password})
	if err != nil{
		return false,-1,a.fail(err)
	}

	result,err := a.circuitBreaker.Call(func(ctx context.Context)(interface{},error){
		return a.checkLogin(ctx,body)
	})

	if err != nil {
		if errors.Is(err,ErrCircuitBreakerOpen) {
			return false,-1,OutputPorts.ErrCircuitBreakerIsOpened
		}
		if errors.Is(err,context.DeadlineExceeded) {
			return false,-1,OutputPorts.ErrRequestTimeOut
		}
		return false,-1,err
	}

	resp,ok := result.(checkLoginResponse)
	if !ok {
		return false,-1,a.fail(errors.New("unexpected response type"))
	}

	if !resp.Data.IsMatched {
		return false,-1,nil
	}
	return true, resp.Data.CustomerID, nil
}

func (a *CustomerServiceAdapter)checkLogin(ctx context.Context,body []byte) (checkLoginResponse,error){
	var result checkLoginResponse

	req,err := http.NewRequestWithContext(ctx,http.MethodPost,os.Getenv("CHECK_CUSTOMER_LOGIN_ENDPOINT"),bytes.NewReader(body))
	if err != nil{
		return result, a.fail(err)
	}
	req.Header.Set("Content-Type","application/json")

	resp,err := a.client.Do(req)
	if err != nil{
		if errors.Is(err, context.DeadlineExceeded) {
			return result, err // the circuit breaker counts this error as a failure
		}
		return result, a.fail(err)
	}

	defer resp.Body.Close()

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return result, a.fail(err)
	}
	if resp.StatusCode == http.StatusOK && !result.IsHasError {
		return result, nil
	}

	switch result.Message {
	case OutputPorts.ErrNoMatchingCustomerAccount.Error():
		return result, OutputPorts.ErrNoMatchingCustomerAccount
	case OutputPorts.ErrAccountStateIsNotActive.Error():
		return result, OutputPorts.ErrAccountStateIsNotActive
	default:
		return result, a.fail(errors.New("customer service responds " + resp.Status + ": " + result.Message))
	}
}

func NewCustomerServiceAdapter(circuitBreaker CircuitBreakerI, logger MyLogger.LoggerI, client *http.Client) *CustomerServiceAdapter {
	if circuitBreaker == nil {
		log.Panicf("Circuit Breaker is not provided")
	}
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	if client == nil {
		log.Panicf("HTTP client is not provided")
	}
	return &CustomerServiceAdapter{circuitBreaker: circuitBreaker, logger: logger, client: client}
}

func (a *CustomerServiceAdapter)fail(err error)error{
	a.logger.PrintError(err.Error(),map[string]string{"location":"CustomerServiceAdapter.IsCustomerLoginInformationValid()"})
	return OutputPorts.ErrSomethingWentWrongInOutPutPortExecution
}