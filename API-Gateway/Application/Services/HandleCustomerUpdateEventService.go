package Services

import (
	DomainObjects "API-Gateway/Application/Domain-Objects"
	InputPorts "API-Gateway/Ports/In"
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"errors"
	"log"
	"time"
)

//implement interface ForUpdatingCustomerInfoByCustomerServiceEvents (output port)
type HandleCustomerUpdateEventService struct{
	logger MyLogger.LoggerI
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount
}

func NewHandleCustomerUpdateEventService(
	logger MyLogger.LoggerI,
	forCRUDCustomerAccount OutputPorts.ForCRUDCustomerAccount,
)(*HandleCustomerUpdateEventService){
	if logger==nil{
		log.Panicf("Logger is not provided")
	} else if forCRUDCustomerAccount==nil{
		log.Panicf("ForCRUDCustomerAccount is not provided")
	}

	return &HandleCustomerUpdateEventService{
		logger: logger,
		forCRUDCustomerAccount: forCRUDCustomerAccount,
	}
}

func (s *HandleCustomerUpdateEventService) HandleNewCustomerEvent(customer DomainObjects.Customer) error{
	err:=s.forCRUDCustomerAccount.InsertNewCustomerAccount(customer.ID, customer.Status, time.Now())
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}
func (s *HandleCustomerUpdateEventService) HandleCustomerStatusUpdate(id int64, status DomainObjects.Statuses) error{
	err:=s.forCRUDCustomerAccount.UpdateCustomerStatus(id, status)
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}
func (s *HandleCustomerUpdateEventService) HandleCustomerPasswordChange(id int64, change_time time.Time) error{
	err:=s.forCRUDCustomerAccount.UpdateCustomerLastPasswordChange(id, change_time)
	if err!=nil{
		if errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutputPortExecution){
			return InputPorts.ErrSomethingWentWrongInInPutPortExecution
		} else{
			log.Panicf("Unknown error: %v", err)
		}
	}

	return nil
}