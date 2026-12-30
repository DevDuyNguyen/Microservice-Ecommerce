package outputports

import (
	DomainObjects "Inventory-Service/Application/Domain/Domain-Objects"
	"context"
	"errors"
)

var ErrInvalidSagaID = errors.New("Saga id is not a valid UUID")
var ErrSomethingWentWrong = errors.New("Something went wrong in the output port execution")

// ForChangingStock changes the stock and stores the reply in one transaction.
// Calling it again with the same saga does not change the stock again, it only sends the same reply.
type ForChangingStock interface {
	ReserveStock(ctx context.Context, command DomainObjects.StockCommand) error
	ReleaseStock(ctx context.Context, command DomainObjects.StockCommand) error
}
