package services

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	OutputPorts "Order-Service/Application/Ports/Out"
	"context"
	"errors"
	"log"
)

const maxQuantity = 1000

type CreatingOrderService struct {
	forStoringOrder OutputPorts.ForStoringOrder
}

func NewCreatingOrderService(forStoringOrder OutputPorts.ForStoringOrder) *CreatingOrderService {
	if forStoringOrder == nil {
		log.Panic("ForStoringOrder is not provided")
	}
	return &CreatingOrderService{forStoringOrder: forStoringOrder}
}

func (s *CreatingOrderService) CreateOrder(ctx context.Context, order DomainObjects.Order) (DomainObjects.Order, error) {
	if order.CustomerID <= 0 {
		return DomainObjects.Order{}, &ValidationError{Field: "customer_id", Mess: "Customer id is invalid"}
	}
	if order.Quantity <= 0 || order.Quantity > maxQuantity {
		return DomainObjects.Order{}, &ValidationError{Field: "quantity", Mess: "Quantity must be from 1 to 1000"}
	}

	price, err := s.forStoringOrder.GetProductPrice(ctx, order.ProductID)
	if errors.Is(err, OutputPorts.ErrProductNotFound) {
		return DomainObjects.Order{}, &ValidationError{Field: "product_id", Mess: "Product does not exist"}
	}
	if err != nil {
		return DomainObjects.Order{}, ErrSomethingWentWrong
	}

	// never trust the amount and the status sent by the client
	order.Amount = price * int64(order.Quantity)
	order.Status = DomainObjects.OrderPending

	created, err := s.forStoringOrder.StartOrderSaga(ctx, order, DomainObjects.SagaReservingStock, DomainObjects.ReserveStock)
	if err != nil {
		return DomainObjects.Order{}, ErrSomethingWentWrong
	}
	return created, nil
}
