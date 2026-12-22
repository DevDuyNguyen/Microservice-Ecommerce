package Services

import (
	"errors"
	"fmt"
)

var ErrSomethingWentWrong = errors.New("Something went wrong in the service execution")

type ValidationError struct {
	Field string
	Mess  string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("Field: %s, Message: %s", e.Field, e.Mess)
}
