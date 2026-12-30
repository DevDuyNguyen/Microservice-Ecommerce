package inputports

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForHandlingSagaReply interface {
	HandleSagaReply(ctx context.Context, reply DomainObjects.OrderSagaReply) error
}
