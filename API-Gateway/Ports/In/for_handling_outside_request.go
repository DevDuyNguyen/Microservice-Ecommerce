package InputPorts

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	OutputPorts "API-Gateway/Ports/Out"
)

type ForHandlingOutsideRequest interface {
	//check if customer can login. If yes, return a signed jwt
	CustomerLogin(email string, password string) (string, error)
	CheckJWTLoginToken(signed_jwt string) (OutputPorts.Identity, error)
	ViewingCustomerAccount(customer_id int64, identity OutputPorts.Identity) (DomainObjects.FullCustomer, error)
	UpdatingCustomerAccount(identity OutputPorts.Identity, customer_id int64, name string, physical_address string) (DomainObjects.FullCustomer, error)
}