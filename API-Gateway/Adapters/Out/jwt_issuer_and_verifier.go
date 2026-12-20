package OutputAdapters

import (
	OutputPorts "API-Gateway/Ports/Out"
	"fmt"
	"log"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type jwtClaims struct {
    CustomerID int64  `json:"customer_id"`
    Role      string `json:"role"`
    jwt.RegisteredClaims
}

//implement interface ForIssueingAndVerifyingJWT (output port)
type JWTIssuerAndVerifier struct {
	secret []byte
    ttl    time.Duration
}

var _ OutputPorts.ForIssueingAndVerifyingJWT= (*JWTIssuerAndVerifier)(nil)

func NewJWTIssuerAndVerifier(secret []byte, ttl time.Duration) (*JWTIssuerAndVerifier, error) {
    if len(secret) < 32 {
        log.Panicf("jwt secret must be at least 32 bytes")
    }
    if ttl <= 0 {
        log.Panicf("jwt ttl must be greater than 0")
    }
    return &JWTIssuerAndVerifier{secret: secret, ttl: ttl}, nil
}

func (s *JWTIssuerAndVerifier) Issue(id OutputPorts.Identity) (string, error) {
    now := time.Now()
    claims := jwtClaims{
        CustomerID: id.CustomerID,
        Role:      string(id.Role),
        RegisteredClaims: jwt.RegisteredClaims{
            Subject:   fmt.Sprint(id.CustomerID),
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
        return OutputPorts.Identity{}, err
    }
    return OutputPorts.Identity{CustomerID: claims.CustomerID, Role: OutputPorts.Roles(claims.Role)}, nil
}