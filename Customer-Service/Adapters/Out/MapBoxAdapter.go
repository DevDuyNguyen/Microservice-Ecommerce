package OutputAdapters

import "errors"

//implement interface ForCheckingValidPhysicalAddress (output port For checking valid physical address)

type MapboxAdapter struct{
	circuitBreaker CircuitBreakerI
}

func NewMapboxAdapter(circuitBreaker CircuitBreakerI) (*MapboxAdapter, error){
	if circuitBreaker==nil{
		return nil, errors.New("CircuitBreaker is not provided")
	}

	return &MapboxAdapter{
		circuitBreaker: circuitBreaker,
	}, nil
}

func (mbAdapter *MapboxAdapter) IsPhysicalAddressValid(addr string) (bool, error){
	
}