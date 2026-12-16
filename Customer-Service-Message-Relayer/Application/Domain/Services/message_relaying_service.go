package services

import (
	OutputPorts "Customer-Service-Message-Relayer/Application/Ports/Out"
	MyLogger "Customer-Service-Message-Relayer/helpers/Logger"
	"log"
)

type MessageRelayingService struct {
	forRetrievingToBeRelayedMessage OutputPorts.ForRetrievingToBeRelayedMessage
	forPublisingCommandMessage OutputPorts.ForPublisingCommandMessage
	logger MyLogger.LoggerI
}

func NewMessageRelayingService(
forRetrievingToBeRelayedMessage OutputPorts.ForRetrievingToBeRelayedMessage,
forPublisingCommandMessage OutputPorts.ForPublisingCommandMessage,
logger MyLogger.LoggerI) (*MessageRelayingService){

	if forRetrievingToBeRelayedMessage==nil{
		log.Panicf("ForRetrievingToBeRelayedMessage is not provided")
	}
	if forPublisingCommandMessage==nil{
		log.Panicf("ForPublisingCommandMessage is not provided")
	}
	if logger==nil{
		log.Panicf("logger is not provided")
	}

	return &MessageRelayingService{
		forRetrievingToBeRelayedMessage: forRetrievingToBeRelayedMessage,
		forPublisingCommandMessage: forPublisingCommandMessage,
		logger: logger,
	}
}

func (a *MessageRelayingService) StartRelayingMessagePeriodically() error{
	
}
	