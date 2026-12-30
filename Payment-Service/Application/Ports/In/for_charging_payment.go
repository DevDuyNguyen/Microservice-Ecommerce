package inputports

import (
	DomainObjects "Payment-Service/Application/Domain/Domain-Objects"
	"context"
)

type ForChargingPayment interface {
	ChargePayment(ctx context.Context, payment DomainObjects.Payment) error
}
