package OutputPorts

import (
	DomainObjects "NotificationService/Application/Domain/Domain-Objects"
)

type ForSendingAnEmail interface {
	SendAnEmail(email DomainObjects.Email) (error)
}