package OutputPorts

import "time"

type Roles string

const (
	Customer Roles = "customer"
)

// Identity is what the application knows about an authenticated customer.
type Identity struct {
	ID         int64 `json:"id"`
	Role       Roles `json:"role"`
	JWTIssueAt time.Time
}

type TokenService interface {
}

type ForIssueingAndVerifyingJWT interface {
	Issue(identity Identity) (string, error)
	Verify(token string) (Identity, error)
}