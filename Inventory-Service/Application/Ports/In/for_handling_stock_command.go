package inputports

import (
	DomainObjects "Inventory-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForHandlingStockCommand interface {
	HandleStockCommand(ctx context.Context, name DomainObjects.SagaCommand, command DomainObjects.StockCommand) error
}
