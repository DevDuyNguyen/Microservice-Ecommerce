package InputPorts

import "errors"

var ErrSomethingWentWrongInInputPortExecution = errors.New("Something went wrong in the input port execution")
var ErrServiceIsCurrentlyUnavailable = errors.New("Service is currently unavailable. Please try again later")
var ErrIncorrectLogin = errors.New("Login information is incorrect")
var ErrInvalidLoginToken = errors.New("Login token is invalid")
