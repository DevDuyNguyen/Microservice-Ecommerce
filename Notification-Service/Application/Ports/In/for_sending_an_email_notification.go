package InputPorts

import (
	DomainObjects "NotificationService/Application/Domain/Domain-Objects"
)

type ForSendingAnEmailNotification interface {
	SendANotificationViaEmail(notification DomainObjects.Email) error
}