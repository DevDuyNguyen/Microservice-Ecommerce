package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/in"
	"notification-service/internal/core/port/out"
)

var _ in.DeliveryUseCase = (*DeliveryService)(nil)

type DeliveryService struct {
	repo        out.NotificationRepository
	senders     map[domain.Channel]out.Sender
	maxAttempts int
	log         *slog.Logger
	now         func() time.Time
}

func NewDeliveryService(repo out.NotificationRepository, senders []out.Sender, maxAttempts int, log *slog.Logger) *DeliveryService {
	m := make(map[domain.Channel]out.Sender, len(senders))
	for _, s := range senders {
		m[s.Channel()] = s
	}
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	return &DeliveryService{repo: repo, senders: m, maxAttempts: maxAttempts, log: log, now: time.Now}
}

func (s *DeliveryService) Deliver(ctx context.Context, id string) error {
	n, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if n.Status != domain.StatusPending {
		// Already handled (duplicate message): delivery must be idempotent.
		s.log.Info("skip notification: not pending", "id", n.ID, "status", n.Status)
		return nil
	}

	sender, ok := s.senders[n.Channel]
	if !ok {
		n.RecordFailedAttempt(fmt.Errorf("no sender for channel %q", n.Channel), s.now().UTC())
		n.MarkFailed(s.now().UTC())
		if err := s.repo.Update(ctx, n); err != nil {
			return err
		}
		return in.ErrGiveUp
	}

	sendErr := sender.Send(ctx, n)
	now := s.now().UTC()

	switch {
	case sendErr == nil:
		n.MarkSent(now)
		if err := s.repo.Update(ctx, n); err != nil {
			return err
		}
		s.log.Info("notification sent", "id", n.ID, "channel", n.Channel, "attempts", n.Attempts+1)
		return nil

	case errors.Is(sendErr, out.ErrSenderUnavailable):
		// Circuit is open: we did not actually try, so do not burn an attempt.
		n.Defer(sendErr.Error(), now)
		if err := s.repo.Update(ctx, n); err != nil {
			return err
		}
		return in.ErrRetryLater

	default:
		n.RecordFailedAttempt(sendErr, now)
		giveUp := n.Attempts >= s.maxAttempts
		if giveUp {
			n.MarkFailed(now)
		}
		if err := s.repo.Update(ctx, n); err != nil {
			return err
		}
		s.log.Warn("notification attempt failed", "id", n.ID, "channel", n.Channel,
			"attempt", n.Attempts, "max_attempts", s.maxAttempts, "error", sendErr)
		if giveUp {
			return in.ErrGiveUp
		}
		return in.ErrRetryLater
	}
}
