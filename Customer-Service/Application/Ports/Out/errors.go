package OutputForts

import "errors"

var ErrNoMatchingCustomerAccount = errors.New("No customer account matching")
var ErrAccountDoesNotHaveVerificationToken = errors.New("Cusomter account does not have verification token")
var ErrVerificationTokenExpired = errors.New("Verification token is expired")
var ErrSomethingWentWrongInOutputPortExecution= errors.New("Something went wrong in the output port execution")
var ErrRequestTimeOut= errors.New("The request is timeout")
var ErrCircuitBreakerIsOpened= errors.New("Circuit breaker is opened, wait for reset time out please")








