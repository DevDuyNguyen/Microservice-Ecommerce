package InputPorts

import (
	DomainObjects "API-GateWay-v2/Application/Domain-Objects"
	"time"
)

type ForUpdatingCustomerInfo interface {
	HandleNewCustomerEvent(customer DomainObjects.Customer) error
	HandleCustomerStatusUpdate(id int64, status DomainObjects.Statuses) error
	HandleCustomerPasswordChange(id int64, change_time time.Time) error
}
