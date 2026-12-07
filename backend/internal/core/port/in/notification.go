// Package in defines the driving (inbound) ports: the use cases that
// inbound adapters (HTTP handler, AMQP consumer) call into the core.
package in

import (
	"context"
	"errors"

	"notification-service/internal/core/domain"
)

type CreateNotificationCommand struct {
	Channel   domain.Channel
	Recipient string
	Subject   string
	Body      string
}

// NotificationUseCase is used by the HTTP adapter.
type NotificationUseCase interface {
	Create(ctx context.Context, cmd CreateNotificationCommand) (*domain.Notification, error)
	Get(ctx context.Context, id string) (*domain.Notification, error)
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Notification, error)
}

var (
	// ErrRetryLater tells the caller to try delivering the notification again later.
	ErrRetryLater = errors.New("delivery should be retried later")
	// ErrGiveUp tells the caller that delivery failed permanently.
	ErrGiveUp = errors.New("delivery failed permanently")
)

// DeliveryUseCase is used by the queue consumer adapter.
// Deliver returns nil, domain.ErrNotFound, ErrRetryLater, ErrGiveUp
// or another (infrastructure) error.
type DeliveryUseCase interface {
	Deliver(ctx context.Context, id string) error
}
