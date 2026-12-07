// Package sender holds outbound adapters implementing out.Sender.
// They are mocks: they log instead of talking to a real SMTP / SMS provider,
// and can fail randomly (FailRate) so retries and the circuit breaker can be observed.
package sender

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"time"

	"notification-service/internal/core/domain"
	"notification-service/internal/core/port/out"
)

// Options configures a mock sender.
type Options struct {
	// FailRate in [0,1]: probability that a send fails.
	FailRate float64
	// Latency simulates the provider round trip.
	Latency time.Duration
}

type mockSender struct {
	channel  domain.Channel
	provider string
	opts     Options
	log      *slog.Logger
}

var _ out.Sender = (*mockSender)(nil)

// NewEmail returns a mock email sender.
func NewEmail(opts Options, log *slog.Logger) out.Sender {
	return &mockSender{channel: domain.ChannelEmail, provider: "smtp", opts: opts, log: log}
}

// NewSMS returns a mock SMS sender.
func NewSMS(opts Options, log *slog.Logger) out.Sender {
	return &mockSender{channel: domain.ChannelSMS, provider: "sms-gateway", opts: opts, log: log}
}

func (s *mockSender) Channel() domain.Channel { return s.channel }

func (s *mockSender) Send(ctx context.Context, n *domain.Notification) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(s.opts.Latency):
	}

	if rand.Float64() < s.opts.FailRate {
		return errors.New(s.provider + ": simulated provider failure")
	}

	s.log.Info("[mock] delivered",
		"channel", s.channel, "to", n.Recipient, "subject", n.Subject, "body", n.Body, "id", n.ID)
	return nil
}
