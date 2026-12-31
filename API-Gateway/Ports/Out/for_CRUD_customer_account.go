package OutputPorts

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	"time"
)

type ForCRUDCustomerAccount interface {
	InsertNewCustomerAccount(id int64, status DomainObjects.Statuses, last_password_update time.Time) error
	UpdateCustomerStatus(id int64, status DomainObjects.Statuses) error
	UpdateCustomerLastPasswordChange(id int64, last_password_update time.Time) error
	GetCustomerByID(id int64) (DomainObjects.Customer, error)
}