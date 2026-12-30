package services

import (
	DomainObjects "Payment-Service/Application/Domain/Domain-Objects"
	OutputPorts "Payment-Service/Application/Ports/Out"
	"context"
	"errors"
	"log"
)

// ChargingPaymentService is a fake: no bank is called, a payment is declined only when its amount is over maxAmount
type ChargingPaymentService struct {
	forStoringPayment OutputPorts.ForStoringPayment
	maxAmount         int64
}

func NewChargingPaymentService(forStoringPayment OutputPorts.ForStoringPayment, maxAmount int64) *ChargingPaymentService {
	if forStoringPayment == nil {
		log.Panic("ForStoringPayment is not provided")
	}
	if maxAmount <= 0 {
		log.Panic("maxAmount must be positive")
	}
	return &ChargingPaymentService{forStoringPayment: forStoringPayment, maxAmount: maxAmount}
}

// ChargePayment returns a *ValidationError when the command is wrong (trying again is useless)
// and ErrSomethingWentWrong for a temporary problem. A declined payment is a normal answer, not an error.
func (s *ChargingPaymentService) ChargePayment(ctx context.Context, payment DomainObjects.Payment) error {
	if payment.Amount <= 0 {
		return &ValidationError{Field: "amount", Mess: "Amount must be positive"}
	}

	payment.Status = DomainObjects.Charged
	if payment.Amount > s.maxAmount {
		payment.Status = DomainObjects.Declined
	}

	err := s.forStoringPayment.StorePayment(ctx, payment)
	if errors.Is(err, OutputPorts.ErrInvalidSagaID) {
		return &ValidationError{Field: "saga_id", Mess: err.Error()}
	}
	if err != nil {
		return ErrSomethingWentWrong
	}
	return nil
}
