package OutputAdapters

import (
	OutputPorts "API-GateWay-v2/Ports/Out"
	"context"
	"errors"
	"sync"
	"time"
)

var ErrCircuitBreakerOpen = errors.New("circuit breaker is opened, wait for reset time out please")

type CircuitBreakerState int

type CircuitBreakerI interface {
	Call(protect_call ProtectedCall) (interface{}, error)
}	

var _ CircuitBreakerI = (*CircuitBreaker)(nil)

const(
	Closed CircuitBreakerState = iota
	Opened
	HalfOpen
)

type CircuitBreaker struct {
	failure_threshold int
	failure_count     int
	state			 CircuitBreakerState
	reset_timeout     time.Duration //second
	invocation_timeout time.Duration //second
	last_circuit_open_time time.Time
	is_retrying bool
	mu sync.RWMutex
}

type ProtectedCall func(ctx context.Context) (interface{}, error)

func (cb *CircuitBreaker) Call(protect_call ProtectedCall) (interface{}, error) {
		// 1. Ask the circuit breaker if this call may go through
	is_trial, err := cb.beforeCall()
	if err != nil {
		return nil, err
	}

	// 2. Make the real call, without holding the lock, limited by invocation_timeout
	ctx, cancel := context.WithTimeout(context.Background(), cb.invocation_timeout)
	defer cancel()
	result, err := protect_call(ctx)

	// 3. Report the result so the circuit breaker can update its state
	cb.afterCall(is_trial, isServiceFailure(err))
	return result, err
}

// isServiceFailure: a wrong email or an inactive account is a valid answer of the called service,
// it must not open the circuit
func isServiceFailure(err error) bool {
	return err != nil &&
		!errors.Is(err, OutputPorts.ErrNoMatchingCustomerAccount) &&
		!errors.Is(err, OutputPorts.ErrAccountStateIsNotActive)
}

func NewCircuitBreaker(failure_threshold int, reset_timeout time.Duration, invocation_timeout time.Duration) *CircuitBreaker {
	if(failure_threshold <= 0 || reset_timeout <= 0 || invocation_timeout <= 0){
		panic(errors.New("failure_threshold, reset_timeout and invocation_timeout must be greater than 0"))
	}
	return &CircuitBreaker{
		failure_threshold: failure_threshold,
		failure_count: 0,
		reset_timeout: reset_timeout,
		invocation_timeout: invocation_timeout,
		last_circuit_open_time: time.Time{},
		is_retrying: false,
		state: Closed,
	}
}

func (cb *CircuitBreaker) beforeCall() (is_trial bool, err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case Closed:
		return false, nil
	case Opened:
		if time.Since(cb.last_circuit_open_time) <= cb.reset_timeout {
			return false, ErrCircuitBreakerOpen
		}
		cb.state = HalfOpen
		fallthrough	
	case HalfOpen:
		if cb.is_retrying {
			return false, ErrCircuitBreakerOpen
		}
		cb.is_retrying = true
		return true, nil
	default:
		return false, errors.New("unknown circuit state")
	}
}

func (cb *CircuitBreaker) afterCall(is_trial bool, failed bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	if is_trial {
		cb.is_retrying = false	
		if failed {	
			cb.Open()
		}else{
			cb.Close()	
		}
		return
	}

	if cb.state != Closed {
		return
	}

	if failed {
		cb.failure_count++
		if cb.failure_count >= cb.failure_threshold {
			cb.Open()
		}
	} else {
		cb.Close()
		return
	}
}

func (cb *CircuitBreaker) Open(){
	cb.state = Opened
	cb.failure_count = 0
	cb.last_circuit_open_time = time.Now()
}

func (cb *CircuitBreaker) Close(){
	cb.state = Closed
	cb.failure_count = 0
	cb.last_circuit_open_time = time.Time{}
}