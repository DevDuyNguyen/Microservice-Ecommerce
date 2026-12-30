package services

import (
	"context"
	"errors"
	"testing"

	DomainObjects "Inventory-Service/Application/Domain/Domain-Objects"
	OutputPorts "Inventory-Service/Application/Ports/Out"
)

type fakeStock struct {
	err    error
	called string
}

func (f *fakeStock) ReserveStock(context.Context, DomainObjects.StockCommand) error {
	f.called = "reserve"
	return f.err
}

func (f *fakeStock) ReleaseStock(context.Context, DomainObjects.StockCommand) error {
	f.called = "release"
	return f.err
}

func TestHandleStockCommand(t *testing.T) {
	cases := []struct {
		name           string
		command        DomainObjects.SagaCommand
		quantity       int32
		storeErr       error
		wantCalled     string
		wantValidation bool
		wantErr        error
	}{
		{name: "reserve", command: DomainObjects.ReserveStock, quantity: 1, wantCalled: "reserve"},
		{name: "release", command: DomainObjects.ReleaseStock, quantity: 1, wantCalled: "release"},
		{name: "unknown command", command: "stock.unknown", quantity: 1, wantValidation: true},
		{name: "negative quantity", command: DomainObjects.ReserveStock, quantity: -1, wantValidation: true},
		{name: "wrong saga id", command: DomainObjects.ReserveStock, quantity: 1, storeErr: OutputPorts.ErrInvalidSagaID, wantCalled: "reserve", wantValidation: true},
		{name: "database is down", command: DomainObjects.ReserveStock, quantity: 1, storeErr: OutputPorts.ErrSomethingWentWrong, wantCalled: "reserve", wantErr: ErrSomethingWentWrong},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stock := &fakeStock{err: c.storeErr}
			err := NewHandlingStockCommandService(stock).HandleStockCommand(context.Background(), c.command, DomainObjects.StockCommand{Quantity: c.quantity})

			if stock.called != c.wantCalled {
				t.Errorf("called %q, want %q", stock.called, c.wantCalled)
			}
			if c.wantValidation {
				if !errors.As(err, new(*ValidationError)) {
					t.Errorf("got %v, want a validation error", err)
				}
			} else if !errors.Is(err, c.wantErr) {
				t.Errorf("got %v, want %v", err, c.wantErr)
			}
		})
	}
}
