package InputAdapters

import (
	InputPorts "employee-service-bootstrapper/Application/Ports/In"
	OutputPorts "employee-service-bootstrapper/Application/Ports/Out"
	MyLogger "employee-service-bootstrapper/helpers/Logger"
	"errors"
	"flag"
	"log"
)

type Command string
const(
	AdminCommand Command="admin"
)

type SubCommand string
const(
	CreateSubCommand SubCommand="create"
	DeactivateSubCommand SubCommand="deactivate"
	ReactivateSubCommand SubCommand="reactivate"
	RemoveSubCommand SubCommand="remove"
)

type CLIAdapter struct {
	logger MyLogger.LoggerI
	forManagingBootstrapAdmin InputPorts.ForManagingBootstrapAdmin
}

func NewCLIAdapter(
	logger MyLogger.LoggerI,
	forManagingBootstrapAdmin InputPorts.ForManagingBootstrapAdmin,
) *CLIAdapter{
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forManagingBootstrapAdmin==nil{
		log.Panicf("ForManagingBootstrapAdmin is not provided")
	}

	return &CLIAdapter{
		logger: logger,
		forManagingBootstrapAdmin: forManagingBootstrapAdmin,
	}
}

func (a *CLIAdapter) Handle(cli_args []string) error {
	if len(cli_args) < 3 {
		return ErrNoEnoughCLIArgs
	}
	
	command:=cli_args[0]
	flag_set:=flag.NewFlagSet("CLIAdapter flag set", flag.ContinueOnError)
	
	switch command{
	case string(AdminCommand):
		return a.handleAdminCommand(cli_args[1], flag_set, cli_args[2:])
	default:
		return &ErrUnknownCommand{
			Command: command,
			Message: "This command is unsupported",
		}
	}
}

func (a *CLIAdapter) handleAdminCommand(sub_command string, flag_set *flag.FlagSet, flag_args []string) error{
	username:=flag_set.String("username", "", "username for bootstrap admin")

	switch sub_command{
	case string(CreateSubCommand):
		password:=flag_set.String("password", "", "password for bootstrap admin")
		
		err:=flag_set.Parse(flag_args)
		if err!=nil{
			a.logger.PrintError(err.Error(), nil)
			return ErrSomethingWentWrong
		}

		if *username==""{
			return &ErrFlagArgumentNoProvided{Argument: "username"}
		}
		if *password==""{
			return &ErrFlagArgumentNoProvided{Argument: "password"}
		}

		err=a.forManagingBootstrapAdmin.CreateBootStrapAdmin(*username, *password)
		if err!=nil{
			if
			errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution)||
			errors.Is(err, InputPorts.ErrBootstrapAdminAlreadyExists)||
			errors.Is(err, InputPorts.ErrPasswordTooLong){
				return err
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
	case string(DeactivateSubCommand):
		err:=flag_set.Parse(flag_args)
		if err!=nil{
			a.logger.PrintError(err.Error(), nil)
			return ErrSomethingWentWrong
		}

		if *username==""{
			return &ErrFlagArgumentNoProvided{Argument: "username"}
		}

		err=a.forManagingBootstrapAdmin.DeactivateBootstrapAdmin(*username)
		if err!=nil{
			if
			errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound)||
			errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution){
				return err
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
	case string(ReactivateSubCommand):
		err:=flag_set.Parse(flag_args)
		if err!=nil{
			a.logger.PrintError(err.Error(), nil)
			return ErrSomethingWentWrong
		}

		if *username==""{
			return &ErrFlagArgumentNoProvided{Argument: "username"}
		}

		err=a.forManagingBootstrapAdmin.ReactivateBootstrapAdmin(*username)
		if err!=nil{
			if
			errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound)||
			errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution){
				return err
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
	case string(RemoveSubCommand):
		err:=flag_set.Parse(flag_args)
		if err!=nil{
			a.logger.PrintError(err.Error(), nil)
			return ErrSomethingWentWrong
		}

		if *username==""{
			return &ErrFlagArgumentNoProvided{Argument: "username"}
		}

		err=a.forManagingBootstrapAdmin.RemoveBootstrapAdmin(*username)
		if err!=nil{
			if
			errors.Is(err, OutputPorts.ErrBootstrapAdminNotFound)||
			errors.Is(err, InputPorts.ErrSomethingWentWrongInInputPortExecution){
				return err
			} else{
				log.Panicf("Unknown error: %v", err)
			}
		}
	default:
		return &ErrUnknownCommand{
			Command: sub_command,
			Message: "This subcommand is unsupported",
		}
	}
	return nil
}