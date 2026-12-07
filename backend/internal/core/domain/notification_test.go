package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewNotificationValidation(t *testing.T) {
	tests := []struct {
		name      string
		channel   Channel
		recipient string
		body      string
		wantField string // "" = valid
	}{
		{"valid email", ChannelEmail, "a@b.com", "hi", ""},
		{"valid sms", ChannelSMS, "+84901234567", "hi", ""},
		{"bad channel", "push", "a@b.com", "hi", "channel"},
		{"empty recipient", ChannelEmail, "  ", "hi", "recipient"},
		{"bad email", ChannelEmail, "nope", "hi", "recipient"},
		{"email with display name", ChannelEmail, "Bob <a@b.com>", "hi", "recipient"},
		{"bad phone", ChannelSMS, "12ab", "hi", "recipient"},
		{"empty body", ChannelEmail, "a@b.com", "   ", "body"},
		{"body too long", ChannelEmail, "a@b.com", strings.Repeat("x", MaxBodyLength+1), "body"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := NewNotification(tt.channel, tt.recipient, "", tt.body, time.Now())
			if tt.wantField == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if n.Status != StatusPending || n.ID == "" {
					t.Fatalf("bad notification: %+v", n)
				}
				return
			}
			var ve *ValidationError
			if !errors.As(err, &ve) || ve.Field != tt.wantField {
				t.Fatalf("err = %v, want validation error on %q", err, tt.wantField)
			}
			if !errors.Is(err, ErrInvalidInput) {
				t.Fatal("validation error should match ErrInvalidInput")
			}
		})
	}
}
