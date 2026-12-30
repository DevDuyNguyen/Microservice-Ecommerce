package services

import (
	"reflect"
	"testing"

	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
)

func TestOrderSaga_Flows(t *testing.T) {
	tests := []struct {
		name         string
		events       []DomainObjects.SagaEvent
		wantCommands []DomainObjects.SagaCommand
		wantState    DomainObjects.SagaState
		wantOrder    DomainObjects.OrderStatus
	}{
		{
			name:         "success",
			events:       []DomainObjects.SagaEvent{DomainObjects.StockReserved, DomainObjects.PaymentCharged},
			wantCommands: []DomainObjects.SagaCommand{DomainObjects.ChargePayment},
			wantState:    DomainObjects.SagaCompleted,
			wantOrder:    DomainObjects.OrderConfirmed,
		},
		{
			name:      "out of stock",
			events:    []DomainObjects.SagaEvent{DomainObjects.StockRejected},
			wantState: DomainObjects.SagaRejected,
			wantOrder: DomainObjects.OrderRejected,
		},
		{
			name: "payment declined releases the stock",
			events: []DomainObjects.SagaEvent{
				DomainObjects.StockReserved, DomainObjects.PaymentDeclined, DomainObjects.StockReleased},
			wantCommands: []DomainObjects.SagaCommand{DomainObjects.ChargePayment, DomainObjects.ReleaseStock},
			wantState:    DomainObjects.SagaRejected,
			wantOrder:    DomainObjects.OrderRejected,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := DomainObjects.SagaReservingStock
			order := DomainObjects.OrderPending
			var commands []DomainObjects.SagaCommand

			for _, event := range tt.events {
				step, ok := NextSagaStep(state, event)
				if !ok {
					t.Fatalf("event %s is not accepted in state %s", event, state)
				}
				state, order = step.NextState, step.OrderStatus
				if step.Command != DomainObjects.NoCommand {
					commands = append(commands, step.Command)
				}
			}

			if state != tt.wantState || order != tt.wantOrder {
				t.Errorf("got state=%s order=%s, want state=%s order=%s", state, order, tt.wantState, tt.wantOrder)
			}
			if !reflect.DeepEqual(commands, tt.wantCommands) {
				t.Errorf("got commands %v, want %v", commands, tt.wantCommands)
			}
		})
	}
}

func TestOrderSaga_IgnoresUnexpectedReplies(t *testing.T) {
	tests := []struct {
		name  string
		state DomainObjects.SagaState
		event DomainObjects.SagaEvent
	}{
		{"duplicated StockReserved", DomainObjects.SagaChargingPayment, DomainObjects.StockReserved},
		{"reply after completed", DomainObjects.SagaCompleted, DomainObjects.PaymentCharged},
		{"payment before stock", DomainObjects.SagaReservingStock, DomainObjects.PaymentCharged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := NextSagaStep(tt.state, tt.event); ok {
				t.Errorf("event %s must be ignored in state %s", tt.event, tt.state)
			}
		})
	}
}
