package InputPorts

import "errors"

var ErrSomethingWentWrongInInPutPortExecution = errors.New("Something went wrong in the input port execution")
var ErrServiceIsCurrentlyUnavailable = errors.New("Service is currently unavailable. Please try again later")
var ErrIncorrectLogin = errors.New("Login information is incorrect")
var ErrUnAuthorized=errors.New("This action is unathorized")


type ErrBadRequest struct{
	Mess string
}
func (e *ErrBadRequest) Error() string{
	return e.Mess
}