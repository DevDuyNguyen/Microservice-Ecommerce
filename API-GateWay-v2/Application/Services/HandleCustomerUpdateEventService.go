package Services

import (
	DomainObjects "API-GateWay-v2/Application/Domain-Objects"
	MyLogger "API-GateWay-v2/Helpers/Logger"
	InputPorts "API-GateWay-v2/Ports/In"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"errors"
	"log"
	"time"
)

var _ InputPorts.ForUpdatingCustomerInfo = (*HandleCustomerUpdateEventService)(nil)

type HandleCustomerUpdateEventService struct {
	logger                 MyLogger.LoggerI
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount
}

func NewHandleCustomerUpdateEventService(
	logger MyLogger.LoggerI,
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount,
) *HandleCustomerUpdateEventService {
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	if forCRUDCustomerAccount == nil {
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}
	return &HandleCustomerUpdateEventService{logger: logger, forCRUDCustomerAccount: forCRUDCustomerAccount}
}

func (s *HandleCustomerUpdateEventService) HandleNewCustomerEvent(customer DomainObjects.Customer) error {
	return toUpdateError(s.forCRUDCustomerAccount.InsertNewCustomerAccount(customer.ID, customer.Status, time.Now()))
}

func (s *HandleCustomerUpdateEventService) HandleCustomerStatusUpdate(id int64, status DomainObjects.Statuses) error {
	return toUpdateError(s.forCRUDCustomerAccount.UpdateCustomerStatus(id, status))
}

func (s *HandleCustomerUpdateEventService) HandleCustomerPasswordChange(id int64, change_time time.Time) error {
	return toUpdateError(s.forCRUDCustomerAccount.UpdateCustomerLastPassworddChange(id, change_time))
}

func toUpdateError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutPutPortExecution) {
		return InputPorts.ErrSomethingWentWrongInInputPortExecution
	}
	log.Panicf("Unknown error: %v", err)
	return nil
}
