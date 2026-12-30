package services

import (
	DomainObjects "Inventory-Service/Application/Domain/Domain-Objects"
	OutputPorts "Inventory-Service/Application/Ports/Out"
	"context"
	"errors"
	"log"
)

type HandlingStockCommandService struct {
	forChangingStock OutputPorts.ForChangingStock
}

func NewHandlingStockCommandService(forChangingStock OutputPorts.ForChangingStock) *HandlingStockCommandService {
	if forChangingStock == nil {
		log.Panic("ForChangingStock is not provided")
	}
	return &HandlingStockCommandService{forChangingStock: forChangingStock}
}

// HandleStockCommand returns a *ValidationError when the command is wrong (trying again is useless)
// and ErrSomethingWentWrong for a temporary problem.
func (s *HandlingStockCommandService) HandleStockCommand(ctx context.Context, name DomainObjects.SagaCommand, command DomainObjects.StockCommand) error {
	// a negative quantity would add stock when reserving
	if command.Quantity <= 0 {
		return &ValidationError{Field: "quantity", Mess: "Quantity must be positive"}
	}

	var err error
	switch name {
	case DomainObjects.ReserveStock:
		err = s.forChangingStock.ReserveStock(ctx, command)
	case DomainObjects.ReleaseStock:
		err = s.forChangingStock.ReleaseStock(ctx, command)
	default:
		return &ValidationError{Field: "command", Mess: "Unknown command " + string(name)}
	}

	if errors.Is(err, OutputPorts.ErrInvalidSagaID) {
		return &ValidationError{Field: "saga_id", Mess: err.Error()}
	}
	if err != nil {
		return ErrSomethingWentWrong
	}
	return nil
}
