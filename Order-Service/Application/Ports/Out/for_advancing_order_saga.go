package outputports

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	"context"
	"errors"
)

var ErrSagaNotFound = errors.New("Saga is not found")

type ForAdvancingOrderSaga interface {
	// AdvanceOrderSaga locks the saga, asks next what to do from its current state, then stores the new state,
	// the order status and the next command in one transaction. Nothing changes when next returns false.
	AdvanceOrderSaga(ctx context.Context, saga_id string, next func(state DomainObjects.SagaState) (DomainObjects.SagaTransition, bool)) error
}
