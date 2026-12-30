package services

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
)

type sagaKey struct {
	state DomainObjects.SagaState
	event DomainObjects.SagaEvent
}

var sagaTransitions = map[sagaKey]DomainObjects.SagaTransition{
	{DomainObjects.SagaReservingStock, DomainObjects.StockReserved}: {
		NextState:   DomainObjects.SagaChargingPayment,
		Command:     DomainObjects.ChargePayment,
		OrderStatus: DomainObjects.OrderPending,
	},
	{DomainObjects.SagaReservingStock, DomainObjects.StockRejected}: {
		NextState:   DomainObjects.SagaRejected,
		Command:     DomainObjects.NoCommand,
		OrderStatus: DomainObjects.OrderRejected,
	},
	{DomainObjects.SagaChargingPayment, DomainObjects.PaymentCharged}: {
		NextState:   DomainObjects.SagaCompleted,
		Command:     DomainObjects.NoCommand,
		OrderStatus: DomainObjects.OrderConfirmed,
	},
	{DomainObjects.SagaChargingPayment, DomainObjects.PaymentDeclined}: {
		NextState:   DomainObjects.SagaReleasingStock,
		Command:     DomainObjects.ReleaseStock,
		OrderStatus: DomainObjects.OrderPending,
	},
	{DomainObjects.SagaReleasingStock, DomainObjects.StockReleased}: {
		NextState:   DomainObjects.SagaRejected,
		Command:     DomainObjects.NoCommand,
		OrderStatus: DomainObjects.OrderRejected,
	},
}

func NextSagaStep(state DomainObjects.SagaState, event DomainObjects.SagaEvent) (DomainObjects.SagaTransition, bool) {
	transition, ok := sagaTransitions[sagaKey{state, event}]
	return transition, ok
}
