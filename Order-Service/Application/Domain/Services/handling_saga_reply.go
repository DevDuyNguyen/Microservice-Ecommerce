package services

import (
	DomainObjects "Order-Service/Application/Domain/Domain-Objects"
	OutputPorts "Order-Service/Application/Ports/Out"
	"context"
	"errors"
	"log"
)

type HandlingSagaReplyService struct {
	forAdvancingOrderSaga OutputPorts.ForAdvancingOrderSaga
}

func NewHandlingSagaReplyService(forAdvancingOrderSaga OutputPorts.ForAdvancingOrderSaga) *HandlingSagaReplyService {
	if forAdvancingOrderSaga == nil {
		log.Panic("ForAdvancingOrderSaga is not provided")
	}
	return &HandlingSagaReplyService{forAdvancingOrderSaga: forAdvancingOrderSaga}
}

// HandleSagaReply returns a *ValidationError when the reply is wrong (trying again is useless)
// and ErrSomethingWentWrong for a temporary problem.
func (s *HandlingSagaReplyService) HandleSagaReply(ctx context.Context, reply DomainObjects.OrderSagaReply) error {
	err := s.forAdvancingOrderSaga.AdvanceOrderSaga(ctx, reply.SagaID,
		func(state DomainObjects.SagaState) (DomainObjects.SagaTransition, bool) {
			return NextSagaStep(state, reply.Event)
		})
	if errors.Is(err, OutputPorts.ErrSagaNotFound) {
		return &ValidationError{Field: "saga_id", Mess: "Saga does not exist"}
	}
	if err != nil {
		return ErrSomethingWentWrong
	}
	return nil
}
