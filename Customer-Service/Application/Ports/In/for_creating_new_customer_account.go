package InputForts

import DomainObjects "Customer-Service/Application/Domain/Domain-Objects"

type ForCreatingNewCustomerAccount interface {
	CustomerRegistration(customer DomainObjects.Customer)(error)
	CustomerAccountActivation(customer_email string, verification_token string)(DomainObjects.Customer,error)
}