package OutputPorts

import (
	DomainObjects "API-GateWay-v2/Application/Domain-Objects"
	"time"
)

type ForCRUDCustomerAccount interface {
	InsertNewCustomerAccount(id int64,status DomainObjects.Statuses,last_password_update time.Time)error
	UpdateCustomerStatus(id int64,status DomainObjects.Statuses)error
	UpdateCustomerLastPassworddChange(id int64,last_password_update time.Time)error
}