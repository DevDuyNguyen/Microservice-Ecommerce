package OutputPorts

type Roles string

const (
	Customer Roles = "customer"
)

type Identity struct{
	CustomerID int64
	Role Roles
}

type ForIssueAndVerifyingJWT interface {
	Issue(Identity Identity)(string,error)
	Verify(token string)(Identity,error)
}