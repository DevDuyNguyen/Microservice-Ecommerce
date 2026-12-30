package services

import (
	"context"
	"errors"
	"testing"

	DomainObjects "Payment-Service/Application/Domain/Domain-Objects"
	OutputPorts "Payment-Service/Application/Ports/Out"
)

type fakePaymentStore struct {
	err    error
	stored *DomainObjects.Payment
}

func (f *fakePaymentStore) StorePayment(_ context.Context, payment DomainObjects.Payment) error {
	f.stored = &payment
	return f.err
}

func TestChargePayment_Decision(t *testing.T) {
	cases := map[int64]DomainObjects.PaymentStatus{
		1:    DomainObjects.Charged,
		1000: DomainObjects.Charged,
		1001: DomainObjects.Declined,
	}
	for amount, want := range cases {
		store := &fakePaymentStore{}
		if err := NewChargingPaymentService(store, 1000).ChargePayment(context.Background(), DomainObjects.Payment{Amount: amount}); err != nil {
			t.Fatal(err)
		}
		if store.stored.Status != want {
			t.Errorf("amount %d: got %s, want %s", amount, store.stored.Status, want)
		}
	}
}

func TestChargePayment_Errors(t *testing.T) {
	store := &fakePaymentStore{}
	err := NewChargingPaymentService(store, 1000).ChargePayment(context.Background(), DomainObjects.Payment{Amount: 0})
	if !errors.As(err, new(*ValidationError)) || store.stored != nil {
		t.Errorf("amount 0: got %v, want a validation error and nothing stored", err)
	}

	store = &fakePaymentStore{err: OutputPorts.ErrInvalidSagaID}
	err = NewChargingPaymentService(store, 1000).ChargePayment(context.Background(), DomainObjects.Payment{Amount: 1})
	if !errors.As(err, new(*ValidationError)) {
		t.Errorf("wrong saga id: got %v, want a validation error", err)
	}

	store = &fakePaymentStore{err: OutputPorts.ErrSomethingWentWrong}
	err = NewChargingPaymentService(store, 1000).ChargePayment(context.Background(), DomainObjects.Payment{Amount: 1})
	if !errors.Is(err, ErrSomethingWentWrong) {
		t.Errorf("database is down: got %v, want ErrSomethingWentWrong", err)
	}
}
