// Package domain holds the business entities. It knows nothing about HTTP,
// databases or message brokers.
package domain

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Channel string

const (
	ChannelEmail Channel = "email"
	ChannelSMS   Channel = "sms"
)

// Channels lists every supported channel.
func Channels() []Channel { return []Channel{ChannelEmail, ChannelSMS} }

func (c Channel) Valid() bool {
	switch c {
	case ChannelEmail, ChannelSMS:
		return true
	}
	return false
}

type Status string

const (
	StatusPending Status = "pending"
	StatusSent    Status = "sent"
	StatusFailed  Status = "failed"
)

func (s Status) Valid() bool {
	switch s {
	case StatusPending, StatusSent, StatusFailed:
		return true
	}
	return false
}

const MaxBodyLength = 2000

var (
	ErrNotFound         = errors.New("notification not found")
	ErrInvalidInput     = errors.New("invalid input")
	ErrQueueUnavailable = errors.New("queue unavailable")
)

// ValidationError describes which field is invalid. errors.Is(err, ErrInvalidInput) is true.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string        { return fmt.Sprintf("%s: %s", e.Field, e.Message) }
func (e *ValidationError) Is(target error) bool { return target == ErrInvalidInput }

var phonePattern = regexp.MustCompile(`^\+?[0-9]{8,15}$`)

type Notification struct {
	ID        string
	Channel   Channel
	Recipient string
	Subject   string
	Body      string
	Status    Status
	Attempts  int
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
	SentAt    *time.Time
}

// NewNotification creates a validated notification in pending state.
func NewNotification(channel Channel, recipient, subject, body string, now time.Time) (*Notification, error) {
	n := &Notification{
		ID:        uuid.NewString(),
		Channel:   channel,
		Recipient: strings.TrimSpace(recipient),
		Subject:   strings.TrimSpace(subject),
		Body:      body,
		Status:    StatusPending,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := n.Validate(); err != nil {
		return nil, err
	}
	return n, nil
}

func (n *Notification) Validate() error {
	if !n.Channel.Valid() {
		return &ValidationError{"channel", "must be one of: email, sms"}
	}
	if n.Recipient == "" {
		return &ValidationError{"recipient", "is required"}
	}
	switch n.Channel {
	case ChannelEmail:
		addr, err := mail.ParseAddress(n.Recipient)
		if err != nil || addr.Address != n.Recipient {
			return &ValidationError{"recipient", "must be a valid email address"}
		}
	case ChannelSMS:
		if !phonePattern.MatchString(n.Recipient) {
			return &ValidationError{"recipient", "must be a phone number (8-15 digits, optional +)"}
		}
	}
	if strings.TrimSpace(n.Body) == "" {
		return &ValidationError{"body", "is required"}
	}
	if len([]rune(n.Body)) > MaxBodyLength {
		return &ValidationError{"body", fmt.Sprintf("must be at most %d characters", MaxBodyLength)}
	}
	return nil
}

// MarkSent records a successful delivery.
func (n *Notification) MarkSent(now time.Time) {
	n.Status = StatusSent
	n.LastError = ""
	n.SentAt = &now
	n.UpdatedAt = now
}

// RecordFailedAttempt counts a real delivery attempt that failed.
func (n *Notification) RecordFailedAttempt(err error, now time.Time) {
	n.Attempts++
	n.LastError = err.Error()
	n.UpdatedAt = now
}

// MarkFailed gives up on the notification.
func (n *Notification) MarkFailed(now time.Time) {
	n.Status = StatusFailed
	n.UpdatedAt = now
}

// Defer notes that delivery was postponed without trying (e.g. circuit open).
// It does not count as an attempt.
func (n *Notification) Defer(reason string, now time.Time) {
	n.LastError = reason
	n.UpdatedAt = now
}

// ListFilter is used to query notifications. Empty fields mean "any".
type ListFilter struct {
	Status  Status
	Channel Channel
	Limit   int
	Offset  int
}
