package Services

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	InputForts "Customer-Service/Application/Ports/In"
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"errors"
	"log"
	"os"
	"regexp"
	"strconv"
	"time"
)

//implement ForCreatingNewCustomerAccount (input port for creating a new customer account)
type CreatingCustomerAccountService struct{
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
	forCheckingValidPhysicalAddress OutputForts.ForCheckingValidPhysicalAddress
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken
	logger MyLogger.LoggerI
}

func NewCreatingCustomerAccountService(forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount, 
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword,
	forCheckingValidPhysicalAddress OutputForts.ForCheckingValidPhysicalAddress,
	forGeneratingAndComparingHashedToken OutputForts.ForGeneratingAndComparingHashedToken,
	logger MyLogger.LoggerI) (*CreatingCustomerAccountService, error){
		if forCRUDCustomerAccount==nil{
			log.Panicf("ForCRUDCustomerAccount is not provided")
		}
		if forHasingAndComparingPassword==nil{
			log.Panicf("ForHasingAndComparingPassword is not provided")
		}
		if forCheckingValidPhysicalAddress==nil{
			log.Panicf("ForCheckingValidPhysicalAddress is not provided")
		}
		if forGeneratingAndComparingHashedToken==nil{
			log.Panicf("ForGeneratingAndComparingHashedToken is not provided")
		}
		if logger==nil{
			log.Panicf("Logger is not provided")
		}

		return &CreatingCustomerAccountService{
			forCRUDCustomerAccount: forCRUDCustomerAccount,
			forHasingAndComparingPassword: forHasingAndComparingPassword,
			forCheckingValidPhysicalAddress: forCheckingValidPhysicalAddress,
			forGeneratingAndComparingHashedToken: forGeneratingAndComparingHashedToken,
			logger: logger,
		}, nil

}

var vnMobileRe = regexp.MustCompile(`^(\+84|0)(3|5|7|8|9)\d{8}$`)
func isValidPhone(s string) bool {
    return vnMobileRe.MatchString(s)
}

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
func isValidEmail(s string) bool {
    return emailRe.MatchString(s)
}

func (s *CreatingCustomerAccountService) newCustomerAccountValidation(customer DomainObjects.Customer) (bool, error){
	if customer.Name==""{
		return false, errors.New("Customer name is not provided")
	}
	//check if valid address with MapBox
	if customer.Email=="" && isValidEmail(customer.Email){
		return false, &InputForts.ValidationError{Field: "Email", Mess: "Customer email is not provided"}
	}
	isEmailAlreadyExist,err:=s.forCRUDCustomerAccount.IsThereAnyExistingCustomerAccountWithEmail(customer.Email)
	if err!=nil{
		if errors.Is(err,OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("unknown error: %v", err)
		}
	} else if isEmailAlreadyExist{
		return false, &InputForts.ValidationError{Field: "Email", Mess: "Customer email already existed"}
	}

	if customer.PhoneNumber=="" &&  isValidPhone(customer.PhoneNumber){
		return false, &InputForts.ValidationError{Field: "Phone Number", Mess: "Customer phone number is not valid"}
	}
	if customer.Password=="" && customer.Password!=customer.ConfirmPassword{
		return false, &InputForts.ValidationError{Field: "Password", Mess: "Customer password is not valid"}
	}
	//check if valid address with MapBox 
	if customer.PhysicalAddress==""{
		return false, &InputForts.ValidationError{Field: "Physical Address", Mess: "Physical address is not provided"}
	}
	is_valid_physical_addr,err:=s.forCheckingValidPhysicalAddress.IsPhysicalAddressValid(customer.PhysicalAddress)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrCircuitBreakerIsOpened)||
		errors.Is(err, OutputForts.ErrRequestTimeOut){
			return false, &InputForts.ServiceNotAvailableError{Mess: "Cannot check if physical address is valid"}
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return false, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("unknown error: %v", err)
		}
	} else if is_valid_physical_addr==false{
		return false, &InputForts.ValidationError{Field: "Physical Address", Mess: "Physical address is not valid"}
	}

	return true, nil
}

func (s *CreatingCustomerAccountService) CustomerRegistration(customer DomainObjects.Customer)(error){
	//Validate customer account registration information
	isCustomerInfoValid, err:=s.newCustomerAccountValidation(customer)
	if !isCustomerInfoValid{
		if errors.As(err, new(*InputForts.ValidationError)) || 
		errors.As(err, new(*InputForts.ServiceNotAvailableError)) ||
		errors.Is(err, InputForts.ErrSomethingWentWrongInInPutPortExecution){
			return err
		} else{
			log.Panicf("unknown error: %v", err)
		}
	}

	//hasing + salting customer password for safe password storage
	hashed_pass, err:=s.forHasingAndComparingPassword.HashPassword(customer.Password)
	customer.Password=hashed_pass

	//generating unique, unpredictable, one-time usage, time-limit verification token
	time_to_live, err:=strconv.Atoi(os.Getenv("TOKEN_TIME_TO_LIVE"))
	if err!=nil{
		s.logger.PrintError(err.Error(), map[string]string{"location":"CreatingCustomerAccountService.CustomerRegistration()"})
		return InputForts.ErrSomethingWentWrongInInPutPortExecution
	}

	verification_token, err:=s.forGeneratingAndComparingHashedToken.GenerateHashedToken(time.Hour*time.Duration(time_to_live))

	//create unactivated customer account using outbox pattern
	err=s.forCRUDCustomerAccount.CreateNewUnactivatedCustomerAccount(customer, verification_token)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return err
		} else{
			log.Panicf("unknown error: %v", err)
		}
	}
	return nil
}

//HERE HERE HERE, STOP HERE
func (s *CreatingCustomerAccountService) CustomerAccountActivation(customer_email string, verification_token string)(DomainObjects.Customer,error){
	is_unactivated,err:=s.forCRUDCustomerAccount.IsAccountWithEmailUnActivated(customer_email)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, err
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}
	
	if !is_unactivated{
		return DomainObjects.Customer{}, InputForts.ErrAccountStateIsNotUnActivated
	}

	hashed_token, err:=s.forCRUDCustomerAccount.GetValidVerificationTokenByAccountEmail(customer_email)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrAccountDoesNotHaveVerificationToken)||
		errors.Is(err, OutputForts.ErrVerificationTokenExpired){
			return DomainObjects.Customer{}, err
		} else if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
		}
	}

	is_match,err:= s.forGeneratingAndComparingHashedToken.Compare(hashed_token, verification_token)
	if err!=nil{
		s.logger.PrintError(err.Error(), map[string]string{"location":"CreatingCustomerAccountService.CustomerAccountActivation()"})
		return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
	}
	if !is_match{
		return DomainObjects.Customer{}, InputForts.ErrVerificationTokenDoesNotMatch
	}

	err=s.forCRUDCustomerAccount.ActivateCustomerAccountByEmail(customer_email)
	if err!=nil{
		if errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			return DomainObjects.Customer{}, InputForts.ErrSomethingWentWrongInInPutPortExecution
		} else if 
		errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputForts.ErrAccountDoesNotHaveVerificationToken){
			return DomainObjects.Customer{}, err
		}
	}

	customer_info,err:=s.forCRUDCustomerAccount.GetCustomerDetailByEmail(customer_email)
	if err!=nil{
		if 
		errors.Is(err, OutputForts.ErrNoMatchingCustomerAccount)||
		errors.Is(err, OutputForts.ErrSomethingWentWrongInOutputPortExecution){
			log.Panicf("Something went wrong, we have just activated an account, but can't retrieve that account info")
		}
	}

	return customer_info, nil
}