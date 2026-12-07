// Package out defines the driven (outbound) ports: what the core needs from
// the outside world. Outbound adapters (postgres, rabbitmq, senders) implement them.
package out

import (
	"context"
	"errors"

	"notification-service/internal/core/domain"
)

// NotificationRepository persists notifications.
type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) error
	GetByID(ctx context.Context, id string) (*domain.Notification, error) // domain.ErrNotFound if missing
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Notification, error)
	Update(ctx context.Context, n *domain.Notification) error
}

// EventPublisher hands a notification over to the asynchronous delivery pipeline.
type EventPublisher interface {
	PublishCreated(ctx context.Context, n *domain.Notification) error
}

// ErrSenderUnavailable means the sender refused to even try (e.g. its circuit
// breaker is open). It is not a delivery attempt.
var ErrSenderUnavailable = errors.New("sender unavailable")

// Sender delivers a notification through one channel.
type Sender interface {
	Channel() domain.Channel
	Send(ctx context.Context, n *domain.Notification) error
}
