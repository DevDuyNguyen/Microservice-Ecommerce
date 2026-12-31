package OutputAdapters

import (
	OutputPorts "API-Gateway/Ports/Out"
	MyLogger "API-Gateway/helpers/Logger"
	"errors"
	"fmt"
	"log"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type jwtClaims struct {
    ID int64  `json:"id"`
    Role      string `json:"role"`
    jwt.RegisteredClaims
}

//implement interface ForIssueingAndVerifyingJWT (output port)
type JWTIssuerAndVerifier struct {
	secret []byte
    ttl    time.Duration
    logger MyLogger.LoggerI
}

var _ OutputPorts.ForIssueingAndVerifyingJWT= (*JWTIssuerAndVerifier)(nil)

func NewJWTIssuerAndVerifier(secret []byte, ttl time.Duration, logger MyLogger.LoggerI) (*JWTIssuerAndVerifier, error) {
    if len(secret) < 32 {
        log.Panic("jwt secret must be at least 32 bytes")
    }
    if ttl <= 0 {
        log.Panic("jwt ttl must be greater than 0")
    }
    if logger==nil{
        log.Panic("Logger is not provided")
    }
    return &JWTIssuerAndVerifier{secret: secret, ttl: ttl, logger: logger}, nil
}

func (s *JWTIssuerAndVerifier) Issue(id OutputPorts.Identity) (string, error) {
    now := time.Now()
    claims := jwtClaims{
        ID: id.ID,
        Role:      string(id.Role),
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   fmt.Sprint(id.ID),
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
        },
    }
    return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
}

func (s *JWTIssuerAndVerifier) Verify(token string) (OutputPorts.Identity, error) {
    claims := &jwtClaims{}
    _, err := jwt.ParseWithClaims(token, claims,
        func(t *jwt.Token) (any, error) { return s.secret, nil },
        jwt.WithValidMethods([]string{"HS256"}),
        jwt.WithExpirationRequired(),
    )
    if err != nil {
        if 
        errors.Is(err, jwt.ErrTokenSignatureInvalid)||
        errors.Is(err, jwt.ErrTokenInvalidClaims){
            return OutputPorts.Identity{}, OutputPorts.ErrInvalidJWTLoginToken
        } else{
            s.logger.PrintError(err.Error(), nil)
            return OutputPorts.Identity{}, OutputPorts.ErrSomethingWentWrongInOutputPortExecution
        }

    }
    return OutputPorts.Identity{
        ID: claims.ID, 
        Role: OutputPorts.Roles(claims.Role),
        JWTIssueAt: claims.IssuedAt.Time,
        }, nil
}