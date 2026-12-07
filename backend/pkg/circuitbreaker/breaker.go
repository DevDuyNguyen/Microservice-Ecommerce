// Package circuitbreaker is a small, dependency-free implementation of the
// circuit breaker pattern.
//
//	         failures >= threshold
//	Closed ─────────────────────────> Open
//	  ^                                 │
//	  │ trial requests succeed          │ OpenTimeout elapsed
//	  │                                 v
//	  └──────────────────────────── HalfOpen ──(trial fails)──> Open
//
// Closed:   calls go through; consecutive failures are counted.
// Open:     calls fail fast with ErrOpen without touching the dependency.
// HalfOpen: a limited number of trial calls are let through to probe
//
//	whether the dependency has recovered.
package circuitbreaker

import (
	"errors"
	"sync"
	"time"
)

// State is the breaker state.
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

var (
	// ErrOpen is returned when the breaker is open and the call was rejected.
	ErrOpen = errors.New("circuit breaker is open")
	// ErrTooManyRequests is returned in half-open state when all trial slots are taken.
	ErrTooManyRequests = errors.New("circuit breaker is half-open: too many requests")
)

// IsRejection reports whether err means the breaker refused to run the call.
func IsRejection(err error) bool {
	return errors.Is(err, ErrOpen) || errors.Is(err, ErrTooManyRequests)
}

// Settings configures a Breaker. Zero values get sensible defaults.
type Settings struct {
	Name string
	// FailureThreshold is the number of consecutive failures that opens the breaker. Default 5.
	FailureThreshold int
	// OpenTimeout is how long the breaker stays open before going half-open. Default 10s.
	OpenTimeout time.Duration
	// HalfOpenMaxRequests is how many trial calls are allowed in half-open state,
	// and how many must succeed to close the breaker again. Default 1.
	HalfOpenMaxRequests int
	// IsFailure decides whether an error counts as a failure. Default: err != nil.
	IsFailure func(err error) bool
	// OnStateChange is called (outside the lock) after every transition.
	OnStateChange func(name string, from, to State)
	// Now is the clock; override it in tests.
	Now func() time.Time
}

type transition struct{ from, to State }

// Breaker is safe for concurrent use.
type Breaker struct {
	s Settings

	mu         sync.Mutex
	state      State
	generation uint64 // bumped on every transition so late results from an old state are ignored
	failures   int    // consecutive failures (closed)
	inFlight   int    // trial calls running (half-open)
	successes  int    // successful trial calls (half-open)
	openedAt   time.Time
	pending    []transition
}

// New creates a Breaker in the closed state.
func New(s Settings) *Breaker {
	if s.FailureThreshold <= 0 {
		s.FailureThreshold = 5
	}
	if s.OpenTimeout <= 0 {
		s.OpenTimeout = 10 * time.Second
	}
	if s.HalfOpenMaxRequests <= 0 {
		s.HalfOpenMaxRequests = 1
	}
	if s.IsFailure == nil {
		s.IsFailure = func(err error) bool { return err != nil }
	}
	if s.Now == nil {
		s.Now = time.Now
	}
	return &Breaker{s: s, state: StateClosed}
}

// Name returns the breaker name.
func (b *Breaker) Name() string { return b.s.Name }

// State returns the current state (moving Open -> HalfOpen if the timeout has elapsed).
func (b *Breaker) State() State {
	b.mu.Lock()
	st := b.currentState(b.s.Now())
	b.unlockAndNotify()
	return st
}

// Execute runs fn if the breaker allows it and records the outcome.
// When the call is rejected fn is not run and ErrOpen / ErrTooManyRequests is returned.
func (b *Breaker) Execute(fn func() error) (err error) {
	gen, err := b.beforeCall()
	if err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			b.afterCall(gen, false)
			panic(r)
		}
	}()

	err = fn()
	b.afterCall(gen, !b.s.IsFailure(err))
	return err
}

func (b *Breaker) beforeCall() (uint64, error) {
	b.mu.Lock()
	defer b.unlockAndNotify()

	switch b.currentState(b.s.Now()) {
	case StateOpen:
		return 0, ErrOpen
	case StateHalfOpen:
		if b.inFlight >= b.s.HalfOpenMaxRequests {
			return 0, ErrTooManyRequests
		}
		b.inFlight++
	}
	return b.generation, nil
}

func (b *Breaker) afterCall(gen uint64, success bool) {
	b.mu.Lock()
	defer b.unlockAndNotify()

	now := b.s.Now()
	state := b.currentState(now)
	if gen != b.generation {
		return // the state changed while the call was running; its result is stale
	}

	switch state {
	case StateClosed:
		if success {
			b.failures = 0
			return
		}
		b.failures++
		if b.failures >= b.s.FailureThreshold {
			b.setState(StateOpen, now)
		}
	case StateHalfOpen:
		b.inFlight--
		if !success {
			b.setState(StateOpen, now)
			return
		}
		b.successes++
		if b.successes >= b.s.HalfOpenMaxRequests {
			b.setState(StateClosed, now)
		}
	}
}

// currentState must be called with mu held.
func (b *Breaker) currentState(now time.Time) State {
	if b.state == StateOpen && !now.Before(b.openedAt.Add(b.s.OpenTimeout)) {
		b.setState(StateHalfOpen, now)
	}
	return b.state
}

// setState must be called with mu held.
func (b *Breaker) setState(to State, now time.Time) {
	if b.state == to {
		return
	}
	from := b.state
	b.state = to
	b.generation++
	b.failures, b.inFlight, b.successes = 0, 0, 0
	if to == StateOpen {
		b.openedAt = now
	}
	b.pending = append(b.pending, transition{from, to})
}

// unlockAndNotify releases mu and then fires OnStateChange for queued transitions,
// so callbacks can safely call back into the breaker.
func (b *Breaker) unlockAndNotify() {
	pending := b.pending
	b.pending = nil
	b.mu.Unlock()

	if b.s.OnStateChange == nil {
		return
	}
	for _, t := range pending {
		b.s.OnStateChange(b.s.Name, t.from, t.to)
	}
}
