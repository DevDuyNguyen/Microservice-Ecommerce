// Package service implements the inbound ports using only the outbound ports.
package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/in"
	"notification-service/internal/core/port/out"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

var _ in.NotificationUseCase = (*NotificationService)(nil)

type NotificationService struct {
	repo      out.NotificationRepository
	publisher out.EventPublisher
	now       func() time.Time
}

func NewNotificationService(repo out.NotificationRepository, publisher out.EventPublisher) *NotificationService {
	return &NotificationService{repo: repo, publisher: publisher, now: time.Now}
}

// Create stores the notification as pending and queues it for delivery.
// If queueing fails the stored notification is returned together with an
// error wrapping domain.ErrQueueUnavailable.
func (s *NotificationService) Create(ctx context.Context, cmd in.CreateNotificationCommand) (*domain.Notification, error) {
	n, err := domain.NewNotification(cmd.Channel, cmd.Recipient, cmd.Subject, cmd.Body, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, n); err != nil {
		return nil, fmt.Errorf("save notification: %w", err)
	}
	if err := s.publisher.PublishCreated(ctx, n); err != nil {
		return n, fmt.Errorf("%w: %w", domain.ErrQueueUnavailable, err)
	}
	return n, nil
}

func (s *NotificationService) Get(ctx context.Context, id string) (*domain.Notification, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, domain.ErrNotFound
	}
	return s.repo.GetByID(ctx, id)
}

func (s *NotificationService) List(ctx context.Context, f domain.ListFilter) ([]domain.Notification, error) {
	if f.Status != "" && !f.Status.Valid() {
		return nil, &domain.ValidationError{Field: "status", Message: "must be one of: pending, sent, failed"}
	}
	if f.Channel != "" && !f.Channel.Valid() {
		return nil, &domain.ValidationError{Field: "channel", Message: "must be one of: email, sms"}
	}
	if f.Limit <= 0 {
		f.Limit = defaultListLimit
	}
	f.Limit = min(f.Limit, maxListLimit)
	f.Offset = max(f.Offset, 0)
	return s.repo.List(ctx, f)
}
