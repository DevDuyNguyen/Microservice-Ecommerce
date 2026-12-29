package OutputPorts

import "errors"

var ErrRequestTimeOut = errors.New("The request is Timeout")
var ErrCircuitBreakerIsOpened = errors.New("circuit breaker is opened,wait for reset time out please")
var ErrSomethingWentWrongInOutPutPortExecution = errors.New("Something went wrong in the output port execution")
var ErrNoMatchingCustomerAccount = errors.New("No customer account matching")
// "Cusomter" is misspelled on purpose: it must be identical to the message sent by Customer Service
var ErrAccountStateIsNotActive = errors.New("Cusomter account is not active")
var ErrInvalidJWTloginToken = errors.New("The jwt login token is invalid")