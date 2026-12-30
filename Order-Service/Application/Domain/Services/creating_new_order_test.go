package services

import (
	"context"
	"errors"
	"testing"

	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	OutputPorts "Order-Service/Application/Ports/Out"
)

type fakeOrderStore struct {
	startErr error
	started  *DomainObjects.Order
	command  DomainObjects.SagaCommand
}

func (f *fakeOrderStore) GetProductPrice(_ context.Context, product_id int64) (int64, error) {
	if product_id != 1 {
		return 0, OutputPorts.ErrProductNotFound
	}
	return 100, nil
}

func (f *fakeOrderStore) StartOrderSaga(_ context.Context, order DomainObjects.Order, _ DomainObjects.SagaState, command DomainObjects.SagaCommand) (DomainObjects.Order, error) {
	if f.startErr != nil {
		return DomainObjects.Order{}, f.startErr
	}
	f.started, f.command = &order, command
	return order, nil
}

func TestCreateOrder_ComputesAmountItself(t *testing.T) {
	store := &fakeOrderStore{}
	_, err := NewCreatingOrderService(store).CreateOrder(context.Background(), DomainObjects.Order{
		CustomerID: 1, ProductID: 1, Quantity: 2, Amount: 1, Status: DomainObjects.OrderConfirmed})
	if err != nil {
		t.Fatal(err)
	}
	if store.started.Amount != 200 || store.started.Status != DomainObjects.OrderPending {
		t.Errorf("got amount=%d status=%s, want 200 PENDING", store.started.Amount, store.started.Status)
	}
	if store.command != DomainObjects.ReserveStock {
		t.Errorf("first command = %s, want %s", store.command, DomainObjects.ReserveStock)
	}
}

func TestCreateOrder_ValidationErrors(t *testing.T) {
	cases := map[string]DomainObjects.Order{
		"customer_id": {CustomerID: 0, ProductID: 1, Quantity: 1},
		"quantity":    {CustomerID: 1, ProductID: 1, Quantity: 0},
		"product_id":  {CustomerID: 1, ProductID: 99, Quantity: 1},
	}
	for field, order := range cases {
		t.Run(field, func(t *testing.T) {
			store := &fakeOrderStore{}
			_, err := NewCreatingOrderService(store).CreateOrder(context.Background(), order)
			var validation_err *ValidationError
			if !errors.As(err, &validation_err) || validation_err.Field != field {
				t.Errorf("got %v, want a validation error on %s", err, field)
			}
			if store.started != nil {
				t.Error("saga was started with an invalid order")
			}
		})
	}
}

func TestCreateOrder_StoreError(t *testing.T) {
	store := &fakeOrderStore{startErr: OutputPorts.ErrSomethingWentWrong}
	_, err := NewCreatingOrderService(store).CreateOrder(context.Background(), DomainObjects.Order{CustomerID: 1, ProductID: 1, Quantity: 1})
	if !errors.Is(err, ErrSomethingWentWrong) {
		t.Errorf("got %v, want ErrSomethingWentWrong", err)
	}
}
