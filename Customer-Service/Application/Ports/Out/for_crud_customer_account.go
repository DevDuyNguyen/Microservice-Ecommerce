package OutputForts

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
)

type ForCRUDCustomerAccount interface {
	CreateNewUnactivatedCustomerAccount(new_customer_account DomainObjects.Customer, verification_token Token) (error)
	IsThereAnyExistingCustomerAccountWithEmail(email string) (bool, error)
	IsThisAccountIDUnActivated(email string) (bool, error)
	GetValidVerificationTokenByAccountEmail(email string) (string, error)
}


