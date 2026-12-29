package OutputAdapters

import (
	MyLogger "API-GateWay-v2/Helpers/Logger"
	OutputPorts "API-GateWay-v2/Ports/Out"
	"log"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type jwtClaims struct{
	CustomerID int64 `json:"customer_id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type JWTIssuerAndVerifier struct{
	secret []byte
	ttl    time.Duration
	logger MyLogger.LoggerI
}

var _ OutputPorts.ForIssueAndVerifyingJWT = (*JWTIssuerAndVerifier)(nil)

func NewJWTIssuerAndVerifier(secret []byte, ttl time.Duration, logger MyLogger.LoggerI) (*JWTIssuerAndVerifier, error) {
	if len(secret) < 32 {
		log.Panicf("JWT secret must be at least 32 bytes")
	}
	if ttl <= 0 {
		log.Panicf("JWT ttl must be greater than 0")
	}
	if logger == nil {
		log.Panicf("Logger is not provided")
	}
	return &JWTIssuerAndVerifier{secret: secret, ttl: ttl, logger: logger}, nil
}


func (j *JWTIssuerAndVerifier) Issue(identity OutputPorts.Identity)(string,error){
	now := time.Now()
	claims := jwtClaims{
		CustomerID: identity.CustomerID,
		Role:       string(identity.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(identity.CustomerID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.ttl)),
		},
	}
	token,err := jwt.NewWithClaims(jwt.SigningMethodHS256,claims).SignedString(j.secret)

	if err != nil {
		j.logger.PrintError(err.Error(),map[string]string{"location":"JWTIssuerVerifier.Issue()"})
		return "",OutputPorts.ErrSomethingWentWrongInOutPutPortExecution
	}

	return token,nil
}

func (j *JWTIssuerAndVerifier) Verify(token string)(OutputPorts.Identity,error){
	claims := &jwtClaims{}
	_,err := jwt.ParseWithClaims(token,claims,func(t *jwt.Token) (any, error) { return j.secret,nil},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return OutputPorts.Identity{}, OutputPorts.ErrInvalidJWTloginToken
	}
	return OutputPorts.Identity{CustomerID: claims.CustomerID, Role: OutputPorts.Roles(claims.Role)}, nil
}