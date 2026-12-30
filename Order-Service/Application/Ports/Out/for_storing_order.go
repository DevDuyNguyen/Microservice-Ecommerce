package outputports

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	"context"
	"errors"
)

var ErrProductNotFound = errors.New("Product is not found")
var ErrSomethingWentWrong = errors.New("Something went wrong in the output port execution")

type ForStoringOrder interface {
	GetProductPrice(ctx context.Context, product_id int64) (int64, error)
	// StartOrderSaga stores the order, its saga and the first command in one transaction
	StartOrderSaga(ctx context.Context, order DomainObjects.Order, state DomainObjects.SagaState, command DomainObjects.SagaCommand) (DomainObjects.Order, error)
}
