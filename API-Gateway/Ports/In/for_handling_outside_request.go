package InputPorts

import OutputPorts "API-Gateway/Ports/Out"

type ForHandlingOutsideRequest interface {
	//check if customer can login. If yes, return a signed jwt
	CustomerLogin(email string, password string) (string, error)
	CheckJWTLoginToken(signed_jwt string) (OutputPorts.Identity, error)
}