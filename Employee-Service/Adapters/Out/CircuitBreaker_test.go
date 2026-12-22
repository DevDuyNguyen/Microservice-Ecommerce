package OutputAdapters

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errCallFailed = errors.New("call failed")

func failingCall(context.Context) (interface{}, error)    { return nil, errCallFailed }
func successfulCall(context.Context) (interface{}, error) { return "ok", nil }

// makes the reset timeout look elapsed, so tests do not have to sleep
func elapseResetTimeout(cb *CircuitBreaker) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.last_circuit_open_time = time.Now().Add(-2 * cb.reset_timeout)
}

func newOpenedCircuitBreaker(t *testing.T) *CircuitBreaker {
	t.Helper()
	cb := NewCircuitBreaker(3, time.Hour, time.Second)
	for i := 0; i < 3; i++ {
		if _, err := cb.Call(failingCall); !errors.Is(err, errCallFailed) {
			t.Fatalf("call %d: error = %v, want the error of the call", i+1, err)
		}
	}
	return cb
}

// calls the breaker and tells whether the protected call was really executed
func isCallExecuted(cb *CircuitBreaker) (bool, error) {
	executed := false
	_, err := cb.Call(func(context.Context) (interface{}, error) {
		executed = true
		return nil, nil
	})
	return executed, err
}

func TestCircuitBreaker_ReturnsResultOfTheCall(t *testing.T) {
	result, err := NewCircuitBreaker(3, time.Hour, time.Second).Call(successfulCall)
	if err != nil || result != "ok" {
		t.Errorf("got (%v, %v), want (ok, nil)", result, err)
	}
}

func TestCircuitBreaker_OpensAtThreshold(t *testing.T) {
	executed, err := isCallExecuted(newOpenedCircuitBreaker(t))
	if executed {
		t.Error("the call was executed although the circuit is opened")
	}
	if !errors.Is(err, ErrCircuitBreakerOpen) {
		t.Errorf("error = %v, want ErrCircuitBreakerOpen", err)
	}
}

func TestCircuitBreaker_SuccessResetsFailureCount(t *testing.T) {
	cb := NewCircuitBreaker(3, time.Hour, time.Second)
	cb.Call(failingCall)
	cb.Call(failingCall)
	cb.Call(successfulCall)
	cb.Call(failingCall)
	cb.Call(failingCall)

	if executed, err := isCallExecuted(cb); !executed {
		t.Errorf("circuit opened without 3 failures in a row: %v", err)
	}
}

func TestCircuitBreaker_SuccessfulTrialCloses(t *testing.T) {
	cb := newOpenedCircuitBreaker(t)
	elapseResetTimeout(cb)

	for i := 0; i < 2; i++ { // the trial, then a normal call
		if executed, err := isCallExecuted(cb); !executed {
			t.Fatalf("call %d was blocked: %v", i+1, err)
		}
	}
}

func TestCircuitBreaker_FailedTrialOpensAgain(t *testing.T) {
	cb := newOpenedCircuitBreaker(t)
	elapseResetTimeout(cb)

	if _, err := cb.Call(failingCall); !errors.Is(err, errCallFailed) {
		t.Fatalf("trial error = %v, want the error of the call", err)
	}
	if executed, _ := isCallExecuted(cb); executed {
		t.Error("circuit did not open again after a failed trial")
	}
}

func TestCircuitBreaker_OnlyOneTrialAtATime(t *testing.T) {
	cb := newOpenedCircuitBreaker(t)
	elapseResetTimeout(cb)

	_, err := cb.Call(func(context.Context) (interface{}, error) {
		// the trial is still running here
		if executed, err := isCallExecuted(cb); executed || !errors.Is(err, ErrCircuitBreakerOpen) {
			t.Errorf("second call during the trial: executed = %v, error = %v", executed, err)
		}
		return nil, nil
	})
	if err != nil {
		t.Errorf("trial error = %v", err)
	}
}

func TestCircuitBreaker_TimeoutCountsAsFailure(t *testing.T) {
	cb := NewCircuitBreaker(1, time.Hour, 10*time.Millisecond)
	_, err := cb.Call(func(ctx context.Context) (interface{}, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want DeadlineExceeded", err)
	}
	if executed, _ := isCallExecuted(cb); executed {
		t.Error("circuit did not open after a timeout")
	}
}
