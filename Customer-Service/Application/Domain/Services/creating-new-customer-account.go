package Services

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
	OutputForts "Customer-Service/Application/Ports/Out"
	"errors"
	"regexp"
)

//implement ForCreatingNewCustomerAccount (input port for creating a new customer account)
type CreatingCustomerAccountService struct{
	forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword
}

func NewCreatingCustomerAccountService(forCRUDCustomerAccount OutputForts.ForCRUDCustomerAccount, 
	forHasingAndComparingPassword OutputForts.ForHasingAndComparingPassword) (*CreatingCustomerAccountService, error){
		if forCRUDCustomerAccount==nil{
			return nil, errors.New("ForCRUDCustomerAccount is not provided")
		}
		if forHasingAndComparingPassword==nil{
			return nil, errors.New("forHasingAndComparingPassword is not provided")
		}

		return &CreatingCustomerAccountService{
			forCRUDCustomerAccount: forCRUDCustomerAccount,
			forHasingAndComparingPassword: forHasingAndComparingPassword,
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

func (*CreatingCustomerAccountService) newCustomerAccountValidation(customer DomainObjects.Customer) (bool, error){
	if customer.Name==""{
		return false, errors.New("Customer name is not provided")
	} else if customer.Email=="" && isValidEmail(customer.Email){
		return false, errors.New("Customer email is not provided")
	} else if customer.PhoneNumber=="" &&  isValidPhone(customer.PhoneNumber){
		return false, errors.New("Customer phone number is not valid")
	} else if customer.Password=="" && customer.Password!=customer.ConfirmPassword{
		return false, errors.New("Customer password is not valid")
	}//check if valid address with MapBox 
	else if customer.PhysicalAddress=="" && {
		return false, errors.New("Customer password is not valid")
	}
}

func (s *CreatingCustomerAccountService) CustomerRegistration(customer DomainObjects.Customer)(error){
	
}