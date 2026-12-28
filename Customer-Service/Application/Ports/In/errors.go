package InputForts

import (
	"errors"
	"fmt"
)

var ErrSomethingWentWrongInInPutPortExecution = errors.New("Something went wrong in the input port execution")
var ErrVerificationTokenDoesNotMatch = errors.New("Customer's verification token does not match database's verification token")
var ErrAccountStateIsNotUnActivated = errors.New("Cusomter account is not unactivated")
var ErrAccountStateIsNotActive = errors.New("Cusomter account is not active")
var ErrUnAuthorized=errors.New("This action is unathorized")
var ErrNoMessageServiceNotAvailable=errors.New("Service is not available")
var ErrPasswordNotMatched=errors.New("Password not matched")


type ServiceNotAvailableError struct{
	Mess string
}
func (e *ServiceNotAvailableError) Error() string{
	return e.Mess
}

type ValidationError struct{
	Field string
	Mess string
}
func (e *ValidationError) Error() string{
	return fmt.Sprintf("Field: %s, Message: %s", e.Field, e.Mess)
}