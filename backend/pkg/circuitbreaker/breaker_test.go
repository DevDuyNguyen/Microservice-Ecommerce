package circuitbreaker

import (
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time          { return c.t }
func (c *fakeClock) Advance(d time.Duration) { c.t = c.t.Add(d) }

func newTestBreaker(t *testing.T, threshold, halfOpenMax int) (*Breaker, *fakeClock, *[]string) {
	t.Helper()
	clock := &fakeClock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	var transitions []string
	b := New(Settings{
		Name:                "test",
		FailureThreshold:    threshold,
		OpenTimeout:         10 * time.Second,
		HalfOpenMaxRequests: halfOpenMax,
		Now:                 clock.Now,
		OnStateChange: func(_ string, from, to State) {
			transitions = append(transitions, from.String()+"->"+to.String())
		},
	})
	return b, clock, &transitions
}

func fail() error    { return errBoom }
func succeed() error { return nil }

func TestOpensAfterConsecutiveFailures(t *testing.T) {
	b, _, _ := newTestBreaker(t, 3, 1)

	for i := 0; i < 2; i++ {
		_ = b.Execute(fail)
	}
	if got := b.State(); got != StateClosed {
		t.Fatalf("after 2 failures: state = %v, want closed", got)
	}

	_ = b.Execute(fail)
	if got := b.State(); got != StateOpen {
		t.Fatalf("after 3 failures: state = %v, want open", got)
	}
}

func TestSuccessResetsFailureCount(t *testing.T) {
	b, _, _ := newTestBreaker(t, 3, 1)

	_ = b.Execute(fail)
	_ = b.Execute(fail)
	_ = b.Execute(succeed)
	_ = b.Execute(fail)
	_ = b.Execute(fail)

	if got := b.State(); got != StateClosed {
		t.Fatalf("state = %v, want closed (failures were not consecutive)", got)
	}
}

func TestOpenRejectsWithoutCalling(t *testing.T) {
	b, _, _ := newTestBreaker(t, 1, 1)
	_ = b.Execute(fail)

	called := false
	err := b.Execute(func() error { called = true; return nil })

	if !errors.Is(err, ErrOpen) {
		t.Fatalf("err = %v, want ErrOpen", err)
	}
	if called {
		t.Fatal("fn was called while breaker was open")
	}
}

func TestHalfOpenAfterTimeoutThenCloses(t *testing.T) {
	b, clock, transitions := newTestBreaker(t, 1, 1)
	_ = b.Execute(fail)

	clock.Advance(9 * time.Second)
	if got := b.State(); got != StateOpen {
		t.Fatalf("before timeout: state = %v, want open", got)
	}

	clock.Advance(time.Second)
	if got := b.State(); got != StateHalfOpen {
		t.Fatalf("after timeout: state = %v, want half-open", got)
	}

	if err := b.Execute(succeed); err != nil {
		t.Fatalf("trial call err = %v", err)
	}
	if got := b.State(); got != StateClosed {
		t.Fatalf("after successful trial: state = %v, want closed", got)
	}

	want := []string{"closed->open", "open->half-open", "half-open->closed"}
	if len(*transitions) != len(want) {
		t.Fatalf("transitions = %v, want %v", *transitions, want)
	}
	for i := range want {
		if (*transitions)[i] != want[i] {
			t.Fatalf("transitions = %v, want %v", *transitions, want)
		}
	}
}

func TestHalfOpenFailureReopens(t *testing.T) {
	b, clock, _ := newTestBreaker(t, 1, 1)
	_ = b.Execute(fail)
	clock.Advance(10 * time.Second)

	_ = b.Execute(fail)
	if got := b.State(); got != StateOpen {
		t.Fatalf("state = %v, want open", got)
	}
}

func TestHalfOpenLimitsTrialRequests(t *testing.T) {
	b, clock, _ := newTestBreaker(t, 1, 1)
	_ = b.Execute(fail)
	clock.Advance(10 * time.Second)

	var innerErr error
	_ = b.Execute(func() error {
		// While the single trial call is running, a second call must be rejected.
		innerErr = b.Execute(succeed)
		return nil
	})

	if !errors.Is(innerErr, ErrTooManyRequests) {
		t.Fatalf("concurrent trial err = %v, want ErrTooManyRequests", innerErr)
	}
	if got := b.State(); got != StateClosed {
		t.Fatalf("state = %v, want closed", got)
	}
}

func TestIsFailureFilter(t *testing.T) {
	ignored := errors.New("ignored")
	b := New(Settings{
		FailureThreshold: 1,
		IsFailure:        func(err error) bool { return err != nil && !errors.Is(err, ignored) },
	})

	err := b.Execute(func() error { return ignored })
	if !errors.Is(err, ignored) {
		t.Fatalf("err = %v, want the original error", err)
	}
	if got := b.State(); got != StateClosed {
		t.Fatalf("state = %v, want closed (error was not a failure)", got)
	}
}
