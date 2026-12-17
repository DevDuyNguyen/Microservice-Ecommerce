package OutputAdapters

import (
	OutputForts "Customer-Service/Application/Ports/Out"
	"context"
	"errors"
	"log"
	"sync"
	"time"
)

//[not done]: not safe from concurrency problems, require solid understanding of concurrency first

type ProtectedCall func(timeout_context context.Context) (interface{}, error)

type CircuitBreakerState int
const (
	Closed CircuitBreakerState =iota
	Opened
	HalfOpened
)

type CircuitBreakerI interface{
	Call(protected_call ProtectedCall) (interface{}, error)
	// SetProtectedCall(call interface{})
}

//implement CircuitBreakerI interface
type CircuitBreaker struct {
	// protected_call     ProtectedCall
	failure_threshold int
	failure_count      int
	reset_timeout      time.Duration //second
	invocation_timeout time.Duration //second
	last_circuit_open_time  time.Time
	is_retrying bool
	mu sync.RWMutex
}

// type CircuitBreakerFactory func(
// 	// protected_call     ProtectedCall,
// 	failure_threshold int,
// 	reset_timeout      float64, //second
// 	invocation_timeout float64, //second
// )(*CircuitBreaker, error)


func NewCircuitBreaker(
	// protected_call     ProtectedCall,
	failure_threshold int,
	reset_timeout      float64, //second
	invocation_timeout float64, //second
)(*CircuitBreaker, error){
	// if protected_call==nil{
	// 	return nil, errors.New("The protected call is not provided")
	// } else 
	if failure_threshold<=3{
		log.Panicf("The failure threshold must be greater than 3")
	} else if reset_timeout<=0{
		log.Panicf("The reset timeout must be greater than 0")
	} else if invocation_timeout==0{
		log.Panicf("The invocation timeout must be greater than 0")
	}

	return &CircuitBreaker{
		// protected_call: protected_call,
		failure_threshold: failure_threshold,
		reset_timeout: time.Duration(reset_timeout*float64(time.Second)),
		invocation_timeout: time.Duration(invocation_timeout*float64(time.Second)),
		failure_count: 0,
		last_circuit_open_time: time.Time{},
		is_retrying: false,
	}, nil
}

func (cb *CircuitBreaker) Call(protected_call ProtectedCall) (interface{}, error){
	ctx, cancel := context.WithTimeout(context.Background(), cb.invocation_timeout)
    defer cancel()

	if cb.state()!=Opened{
		cb.mu.Lock()
		if cb.state()==HalfOpened && !cb.is_retrying{
			cb.is_retrying=true
		}
		cb.mu.Unlock()
		
		result, err:= protected_call(ctx)
		if errors.Is(err, context.DeadlineExceeded){
			cb.recordFailure()
			return nil, OutputForts.ErrRequestTimeOut
		}else{
			cb.reset()
			return result, err
		}
	} else {
		return nil, OutputForts.ErrCircuitBreakerIsOpened
	}
}

func (cb *CircuitBreaker) recordFailure(){
	if cb.is_retrying{
		cb.is_retrying=false
		cb.last_circuit_open_time=time.Now()
		return
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.failure_count+=1

	if cb.failure_count>=cb.failure_threshold{
		cb.last_circuit_open_time=time.Now()
	}
}
func (cb *CircuitBreaker) reset(){
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failure_count=0
	cb.last_circuit_open_time=time.Time{}
	cb.is_retrying=false
}

func (cb *CircuitBreaker) state()(CircuitBreakerState){
	if !cb.last_circuit_open_time.IsZero() && time.Now().Sub(cb.last_circuit_open_time)>=cb.reset_timeout{
		return HalfOpened
	} else if !cb.last_circuit_open_time.IsZero(){
		return Opened
	} else{
		return Closed
	}
}