package OutputAdapters

import (
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log"
	"time"
)

//implement interface ForGeneratingAndComparingHashedToken (output port for genearating and comparing hashed token)
type HashedTokenGeneratorComparer struct {
	logger MyLogger.LoggerI
}

func NewHashedTokenGeneratorComparer(logger MyLogger.LoggerI)(*HashedTokenGeneratorComparer,error){
	if logger==nil{
		log.Panicf("Logger is not provided")
	}

	return &HashedTokenGeneratorComparer{logger: logger}, nil
	
}

func (t *HashedTokenGeneratorComparer) GenerateHashedToken(time_to_live time.Duration) (OutputForts.Token, error){
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		log.Panicf("Unknown error: %v", err)
    }
	plain_text_token := base64.RawURLEncoding.EncodeToString(b)
	hashed_bytes := sha256.Sum256([]byte(plain_text_token))
	hashed_token:=hex.EncodeToString(hashed_bytes[:])

	return OutputForts.Token{
		PlainTextToken: plain_text_token,
		HashedToken: hashed_token,
		ExpiresAt: time.Now().Add(time_to_live),
	}, nil
}
func (t *HashedTokenGeneratorComparer) Compare(hashed_token string, plain_text_token string) (bool, error){
	hashed_bytes:=sha256.Sum256([]byte(plain_text_token))
	hashed_hex:=hex.EncodeToString(hashed_bytes[:])
	
	return hashed_token==hashed_hex, nil
}