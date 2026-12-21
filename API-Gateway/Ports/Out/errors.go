package OutputPorts

import "errors"

var ErrRequestTimeOut = errors.New("The request is timeout")
var ErrCircuitBreakerIsOpened = errors.New("Circuit breaker is opened, wait for reset time out please")
var ErrSomethingWentWrongInOutputPortExecution= errors.New("Something went wrong in the output port execution")
var ErrNoMatchingCustomerAccount = errors.New("No customer account matching")
var ErrAccountStateIsNotActive = errors.New("Cusomter account is not active")
var ErrInvalidJWTLoginToken= errors.New("The jwt login token is invalid")