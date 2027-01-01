package InputPorts

import "errors"

var ErrSomethingWentWrongInInputPortExecution = errors.New("something went wrong in input port execution")

var ErrBootstrapAdminAlreadyExists = errors.New("bootstrap admin already exists")

var ErrPasswordTooLong = errors.New("password must not exceed 72 bytes")