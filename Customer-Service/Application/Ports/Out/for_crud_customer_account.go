package OutputForts

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
)

type ForCRUDCustomerAccount interface {
	CreateNewUnactivatedCustomerAccount(new_customer_account DomainObjects.Customer) (error)
	IsThereAnyExistingCustomerAccountWithEmail(email string) (bool, error)
}