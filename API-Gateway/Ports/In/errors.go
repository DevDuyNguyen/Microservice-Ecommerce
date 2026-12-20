package InputPorts

import "errors"

var ErrSomethingWentWrongInInPutPortExecution = errors.New("Something went wrong in the input port execution")
var ErrServiceIsCurrentlyUnavailable = errors.New("Service is currently unavailable. Please try again later")
var ErrIncorrectLogin = errors.New("Login information is incorrect")