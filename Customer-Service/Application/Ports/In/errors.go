package InputForts

import "errors"

var ErrSomethingWentWrongInInPutPortExecution = errors.New("Something went wrong in the input port execution")
var ErrVerificationTokenDoesNotMatch = errors.New("Customer's verification token does not match database's verification token")

