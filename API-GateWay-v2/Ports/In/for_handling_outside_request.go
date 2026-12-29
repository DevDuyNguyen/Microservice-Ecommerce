package InputPorts

import OutputPorts "API-GateWay-v2/Ports/Out"

type ForHandlingOutsideRequest interface {
	// returns a signed JWT when the login information is correct
	CustomerLogin(email string, password string) (string, error)
	CheckJWTLoginToken(token string) (OutputPorts.Identity, error)
}
