package InputAdapters

import (
	"errors"
	"fmt"
)

var ErrNoEnoughCLIArgs= errors.New("Not enough command line argument variables")
var ErrSomethingWentWrong= errors.New("Something went wrong")

type ErrUnknownCommand struct {
	Command string
	Message string
}
func (e *ErrUnknownCommand) Error() string {
	return fmt.Sprintf("Command %s: %s", e.Command, e.Message)
}

type ErrFlagArgumentNoProvided struct {
	Argument string
}
func (e *ErrFlagArgumentNoProvided) Error() string {
	return fmt.Sprintf("Argument %s is not provided", e.Argument)
}

