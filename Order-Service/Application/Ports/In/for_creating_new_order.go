package inputports

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForCreatingNewOrder interface {
	CreateOrder(ctx context.Context, order DomainObjects.Order) (DomainObjects.Order, error)
}
