package InputPorts

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	"time"
)

type ForUpdatingCustomerInfoByCustomerServiceEvents interface {
	HandleNewCustomerEvent(customer DomainObjects.Customer) error
	HandleCustomerStatusUpdate(id int64, status DomainObjects.Statuses) error
	HandleCustomerPasswordChange(id int64, change_time time.Time) error
}