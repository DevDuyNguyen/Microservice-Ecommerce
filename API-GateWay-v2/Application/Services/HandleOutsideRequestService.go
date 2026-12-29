package Services

import (
	MyLogger "API-GateWay-v2/Helpers/Logger"
	InputPorts "API-GateWay-v2/Ports/In"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"errors"
	"log"
)

var _ InputPorts.ForHandlingOutsideRequest = (*HandleOutsideRequestService)(nil)

type HandleOutsideRequestService struct {
	logger                   MyLogger.LoggerI
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin
	forIssueAndVerifyingJWT  OutputPorts.ForIssueAndVerifyingJWT
}

func NewHandleOutsideRequestService(
	logger MyLogger.LoggerI,
	forCheckingCustomerLogin OutputPorts.ForCheckingCustomerLogin,
	forIssueAndVerifyingJWT OutputPorts.ForIssueAndVerifyingJWT,
) *HandleOutsideRequestService {
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	if forCheckingCustomerLogin == nil {
		log.Panicf("ForCheckingCustomerLogin is not provided")
	}
	if forIssueAndVerifyingJWT == nil {
		log.Panicf("ForIssueAndVerifyingJWT is not provided")
	}
	return &HandleOutsideRequestService{
		logger:                   logger,
		forCheckingCustomerLogin: forCheckingCustomerLogin,
		forIssueAndVerifyingJWT:  forIssueAndVerifyingJWT,
	}
}

func (s *HandleOutsideRequestService) CustomerLogin(email string, password string) (string, error) {
	// 1. ask Customer Service
	is_valid, customer_id, err := s.forCheckingCustomerLogin.IsCustomerLoginInformationValid(email, password)
	if err != nil {
		return "", toLoginError(err)
	}
	if !is_valid {
		return "", InputPorts.ErrIncorrectLogin
	}

	// 2. issue the token
	token, err := s.forIssueAndVerifyingJWT.Issue(OutputPorts.Identity{
		CustomerID: customer_id,
		Role:       OutputPorts.Customer,
	})
	if err != nil {
		return "", InputPorts.ErrSomethingWentWrongInInputPortExecution
	}
	return token, nil
}

func (s *HandleOutsideRequestService) CheckJWTLoginToken(token string) (OutputPorts.Identity, error) {
	identity, err := s.forIssueAndVerifyingJWT.Verify(token)
	if err != nil {
		if errors.Is(err, OutputPorts.ErrInvalidJWTloginToken) {
			return OutputPorts.Identity{}, InputPorts.ErrInvalidLoginToken
		}
		log.Panicf("Unknown error: %v", err)
	}
	return identity, nil
}

// toLoginError translates the errors of the output port into errors of the input port
func toLoginError(err error) error {
	switch {
	case errors.Is(err, OutputPorts.ErrNoMatchingCustomerAccount),
		errors.Is(err, OutputPorts.ErrAccountStateIsNotActive):
		return InputPorts.ErrIncorrectLogin
	case errors.Is(err, OutputPorts.ErrCircuitBreakerIsOpened),
		errors.Is(err, OutputPorts.ErrRequestTimeOut):
		return InputPorts.ErrServiceIsCurrentlyUnavailable
	case errors.Is(err, OutputPorts.ErrSomethingWentWrongInOutPutPortExecution):
		return InputPorts.ErrSomethingWentWrongInInputPortExecution
	default:
		log.Panicf("Unknown error: %v", err)
		return nil
	}
}
