// Package resilience wraps outbound adapters with a circuit breaker.
// The wrappers implement the same outbound ports (decorator pattern), so the
// core never knows a breaker is involved.
package resilience

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/out"
	"notification-service/pkg/circuitbreaker"
)

// BreakerConfig is the subset of circuitbreaker.Settings exposed via config.
type BreakerConfig struct {
	FailureThreshold    int
	OpenTimeout         time.Duration
	HalfOpenMaxRequests int
}

// NewBreaker builds a breaker that logs its transitions and ignores context
// cancellation (our own shutdown is not the dependency's fault).
func NewBreaker(name string, cfg BreakerConfig, log *slog.Logger) *circuitbreaker.Breaker {
	return circuitbreaker.New(circuitbreaker.Settings{
		Name:                name,
		FailureThreshold:    cfg.FailureThreshold,
		OpenTimeout:         cfg.OpenTimeout,
		HalfOpenMaxRequests: cfg.HalfOpenMaxRequests,
		IsFailure: func(err error) bool {
			return err != nil && !errors.Is(err, context.Canceled)
		},
		OnStateChange: func(name string, from, to circuitbreaker.State) {
			log.Warn("circuit breaker state changed", "breaker", name, "from", from.String(), "to", to.String())
		},
	})
}

// ---- Sender ----

type SenderBreaker struct {
	next out.Sender
	cb   *circuitbreaker.Breaker
}

var _ out.Sender = (*SenderBreaker)(nil)

func NewSenderBreaker(next out.Sender, cb *circuitbreaker.Breaker) *SenderBreaker {
	return &SenderBreaker{next: next, cb: cb}
}

func (s *SenderBreaker) Channel() domain.Channel { return s.next.Channel() }

func (s *SenderBreaker) Send(ctx context.Context, n *domain.Notification) error {
	err := s.cb.Execute(func() error { return s.next.Send(ctx, n) })
	if circuitbreaker.IsRejection(err) {
		// Translate the library error into the port's error so the core stays decoupled.
		return fmt.Errorf("%w: %s: %w", out.ErrSenderUnavailable, s.cb.Name(), err)
	}
	return err
}

// ---- EventPublisher ----

type PublisherBreaker struct {
	next out.EventPublisher
	cb   *circuitbreaker.Breaker
}

var _ out.EventPublisher = (*PublisherBreaker)(nil)

func NewPublisherBreaker(next out.EventPublisher, cb *circuitbreaker.Breaker) *PublisherBreaker {
	return &PublisherBreaker{next: next, cb: cb}
}

func (p *PublisherBreaker) PublishCreated(ctx context.Context, n *domain.Notification) error {
	return p.cb.Execute(func() error { return p.next.PublishCreated(ctx, n) })
}
