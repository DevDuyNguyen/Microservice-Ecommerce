package Services

import (
	MyLogger "API-GateWay-v2/Helpers/Logger"
	InputPorts "API-GateWay-v2/Ports/In"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"errors"
	"os"
	"testing"
)

type fakeLogin struct {
	valid bool
	id    int64
	err   error
}

func (f fakeLogin) IsCustomerLoginInformationValid(email string, password string) (bool, int64, error) {
	return f.valid, f.id, f.err
}

type fakeJWT struct{}

func (fakeJWT) Issue(identity OutputPorts.Identity) (string, error) { return "token", nil }
func (fakeJWT) Verify(token string) (OutputPorts.Identity, error) {
	return OutputPorts.Identity{}, OutputPorts.ErrInvalidJWTloginToken
}

func TestCustomerLogin(t *testing.T) {
	logger, _ := MyLogger.New(os.Stderr, MyLogger.LevelError)
	tests := []struct {
		name      string
		login     fakeLogin
		wantToken string
		wantErr   error
	}{
		{"correct login", fakeLogin{valid: true, id: 7}, "token", nil},
		{"wrong password", fakeLogin{id: -1}, "", InputPorts.ErrIncorrectLogin},
		{"unknown email", fakeLogin{err: OutputPorts.ErrNoMatchingCustomerAccount}, "", InputPorts.ErrIncorrectLogin},
		{"inactive account", fakeLogin{err: OutputPorts.ErrAccountStateIsNotActive}, "", InputPorts.ErrIncorrectLogin},
		{"timeout", fakeLogin{err: OutputPorts.ErrRequestTimeOut}, "", InputPorts.ErrServiceIsCurrentlyUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewHandleOutsideRequestService(logger, tt.login, fakeJWT{})
			token, err := s.CustomerLogin("a@b.c", "123")
			if token != tt.wantToken || !errors.Is(err, tt.wantErr) {
				t.Fatalf("got %q, %v; want %q, %v", token, err, tt.wantToken, tt.wantErr)
			}
		})
	}
}
