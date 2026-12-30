package Services

import (
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

//implement interface ForResettingCustomerAccountPassword (input port)
type PasswordResetService struct{
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken
	logger MyLogger.LoggerI
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword
}

var _ InputForts.ForResettingCustomerAccountPassword= (*PasswordResetService)(nil)

func NewPasswordResetService(
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount,
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken,
	logger MyLogger.LoggerI,
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword,
) *PasswordResetService{
	if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}
	if forGeneratingAndComparingHashedToken==nil{
		log.Panicf("ForGeneratingAndComparingHashedToken is not provided")
	}
	if logger==nil{
		log.Panicf("Logger is not provided")
	}
	if forHasingAndComparingPassword==nil{
		log.Panicf("ForHasingAndComparingPassword is not provided")
	}

	return &PasswordResetService{
		forCRUDCustomerAccount: forCRUDCustomerAccount,
		forGeneratingAndComparingHashedToken: forGeneratingAndComparingHashedToken,
		logger: logger,
		forHasingAndComparingPassword: forHasingAndComparingPassword,
	}
}

func (s *PasswordResetService) CreatePasswordResetTokenAndEmailNotification(cust_email string) error{
	is_valid_account,err:=s.forCRUDCustomerAccount.IsCustomerActive(cust_email)
	if err!=nil{
		if errors.Is(err,OutputForts.ErrNoMatchingCustomerAccount){
			return err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	if !is_valid_account{
		return InputForts.ErrAccountStateIsNotActive
	}

	ttl, err:=strconv.Atoi(os.Getenv("PASSWORD_RESET_TOKEN_TIME_TO_LIVE"))
	if err!=nil{
		s.logger.PrintError(err.Error(), nil)
		return InputForts.ErrSomethingWentWrongInInPutPortExecution
	}

	customer_detail,err:=s.forCRUDCustomerAccount.GetCustomerDetailByEmail(cust_email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount){
			s.logger.PrintFatal(fmt.Sprintf("Customer email %s have just been checked for active status, but now database can't find it", cust_email), nil)
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown erro: %v", err)
		}
	}

	token, _:=s.forGeneratingAndComparingHashedToken.GenerateHashedToken(time.Duration(ttl)*time.Hour)
	
	err=s.forCRUDCustomerAccount.CreatePasswordResetToken(customer_detail.ID, cust_email, token)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}

func (s *PasswordResetService) ResetCustomerPassword(cust_id int64, new_pass string, confirmed_pass string, pass_reset_token string) error{
	if new_pass!=confirmed_pass{
		return &InputForts.ValidationError{
			Field: "Password",
			Mess: "Confirm password does not match new password",
		}
	}
	
	is_valid_account,err:=s.forCRUDCustomerAccount.IsCustomerActiveById(cust_id)
	if err!=nil{
		if errors.Is(err,OutputForts.ErrNoMatchingCustomerAccount){
			return err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}
	if !is_valid_account{
		return InputForts.ErrAccountStateIsNotActive
	}

	db_reset_token, err:= s.forCRUDCustomerAccount.GetValidPasswordResetTokenByAccountID(cust_id)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrAccountHasNoPasswordResetToken)||
		errors.Is(err, OutputForts.ErrTokenExpired){
			return err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		}else {
			log.Panicf("Unknown error: %v", err)
		}
	}

	is_matched,_:=s.forGeneratingAndComparingHashedToken.Compare(db_reset_token, pass_reset_token)
	if !is_matched{
		return &InputForts.ValidationError{
			Field: "Reset token",
			Mess: "Invalid reset token",
		}
	}

	new_hashed_pass,_:= s.forHasingAndComparingPassword.HashPassword(new_pass)

	err= s.forCRUDCustomerAccount.ResetCustomerPassword(cust_id, new_hashed_pass)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else {
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}