package InputPorts

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	OutputPorts "API-Gateway/Ports/Out"
)

type ForHandlingCustomerServiceRequest interface {
	//check if customer can login. If yes, return a signed jwt
	CustomerLogin(email string, password string) (string, error)
	CheckJWTLoginToken(signed_jwt string) (OutputPorts.Identity, error)
	ViewingCustomerAccount(customer_id int64, identity OutputPorts.Identity) (DomainObjects.FullCustomer, error)
	UpdatingCustomerAccount(identity OutputPorts.Identity, customer_id int64, name string, physical_address string) (DomainObjects.FullCustomer, error)
	UpdateCustomerPassword(identity OutputPorts.Identity, customer_id int64, old_pass string, new_pass string) (string, error)
	//ask customer service to create a password reset token and email it to the customer
	ForgotPassword(email string) (string, error)
	//ask customer service to set a new password using the password reset token
	ResetPassword(customer_id int64, new_password string, confirmed_password string, reset_token string) (string, error)
}