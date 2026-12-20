package InputPorts

type ForHandlingOutsideRequest interface {
	CustomerLogin(email string, password string) (string, error)
}