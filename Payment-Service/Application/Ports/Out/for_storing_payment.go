package outputports

import (
	DomainObjects "Payment-Service/Application/Domain/Domain-Objects"
	"context"
	"errors"
)

var ErrInvalidSagaID = errors.New("Saga id is not a valid UUID")
var ErrSomethingWentWrong = errors.New("Something went wrong in the output port execution")

type ForStoringPayment interface {
	// StorePayment stores the payment and the reply in one transaction.
	// When the saga already has a payment, nothing is charged again and the reply of the first payment is sent again.
	StorePayment(ctx context.Context, payment DomainObjects.Payment) error
}
