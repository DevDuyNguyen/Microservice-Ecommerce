package OutputForts

import (
	DomainObjects "Customer-Service/Application/Domain/Domain-Objects"
)

type ForCRUDCustomerAccount interface {
	CreateNewUnactivatedCustomerAccount(new_customer_account DomainObjects.Customer, verification_token Token) (error)
	IsThereAnyExistingCustomerAccountWithEmail(email string) (bool, error)
	IsAccountWithEmailUnActivated(email string) (bool, error)
	GetValidVerificationTokenByAccountEmail(email string) (string, error)
	// RemoveVerificationTokenByCustomerAccountEmail(email string) error
	ActivateCustomerAccountByEmail(email string) error
	GetCustomerDetailByEmail(email string) (DomainObjects.Customer, error)
	GetCustomerPasswordByEmail(email string) (string, error)
	IsCustomerActive(email string) (bool, error)
	GetCustomerDetailByID(id int64) (DomainObjects.Customer, error)
	UpdateNameAndAddress(id int64, name string, addr string) (error)
	UpdateCustomerPassword(id int64, new_pass string) (error)
	GetHashedCustomerPasswordByID(id int64) (string, error)
	CreatePasswordResetToken(cust_id int64, cust_email string, token Token) error
	GetValidPasswordResetTokenByAccountID(id int64) (string, error)
	ResetCustomerPassword(cust_id int64, hashed_pass string) error
	IsCustomerActiveById(cust_id int64) (bool, error)
	// GetCustomerIdByEmail(cust_email string) (int64, error)
}


