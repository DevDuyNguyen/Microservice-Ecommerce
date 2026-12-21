package InputPorts

type ForHandlingOutsideRequest interface {
	//check if customer can login. If yes, return a signed jwt
	CustomerLogin(email string, password string) (string, error)
}