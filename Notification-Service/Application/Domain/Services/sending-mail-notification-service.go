package services

import (
	DomainObjects "NotificationService/Application/Domain/Domain-Objects"
	OutputPorts "NotificationService/Application/Ports/Out"
	"errors"
)

// This service implements the input port ForSendingAnEmailNotification
type SendingMailNotificationService struct{
	forSendingAnEmail OutputPorts.ForSendingAnEmail
}

func NewSendingMailNotificationService(forSendingAnEmail OutputPorts.ForSendingAnEmail) (*SendingMailNotificationService,error){
	if forSendingAnEmail==nil{
		return nil, errors.New("Adapter for output port ForSendingAnEmail is not provided")
	}

	return &SendingMailNotificationService{
		forSendingAnEmail: forSendingAnEmail,
	}, nil
}

func (service *SendingMailNotificationService) SendANotificationViaEmail(notification DomainObjects.Email) error{
	err:=service.forSendingAnEmail.SendAnEmail(notification)
	if err!=nil{
		return err 
	}
	return nil
}