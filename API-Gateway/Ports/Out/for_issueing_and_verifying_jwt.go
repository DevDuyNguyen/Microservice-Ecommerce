package OutputPorts

type Roles string

const (
	Customer Roles = "customer"
)

// Identity is what the application knows about an authenticated customer.
type Identity struct {
	CustomerID int64
	Role       Roles
}

type TokenService interface {
}

type ForIssueingAndVerifyingJWT interface {
	Issue(identity Identity) (string, error)
	Verify(token string) (Identity, error)
}