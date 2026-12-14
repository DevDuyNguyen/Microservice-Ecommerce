package Services

import (
	"errors"
	"fmt"
)

var ErrServiceNotAvailable= errors.New("Service is currently not available, please try again later")
var ErrSomethingWentWrong= errors.New("Something went wrong in the service execution")

type ValidationError struct{
	Field string
	Mess string
}
func (e *ValidationError) Error() string{
	return fmt.Sprintf("Field: %s, Message: %s", e.Field, e.Mess)
}

type ConfigurationError struct{
	Component string
	Mess string
}
func (e *ConfigurationError) Error() string{
	return fmt.Sprintf("Compoenent: %s, Message: %s", e.Component, e.Mess)
}

type ServiceNotAvailableError struct{
	Mess string
}
func (e *ServiceNotAvailableError) Error() string{
	return fmt.Sprintf(e.Mess)
}