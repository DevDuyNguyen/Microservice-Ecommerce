package OutputAdapters

import (
	OutputForts "Customer-Service/Application/Ports/Out"
	MyLogger "Customer-Service/helpers/Logger"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log"
)

//implement interface ForGeneratingAndHashingAndComparingToken (output port for genearating and hasing and comparing token)
type TokenHasherAdapter struct {
	logger MyLogger.LoggerI
}

func (t *TokenHasherAdapter) GenerateHashedToken(pass string) (OutputForts.Token, error){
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
	}, nil

}
func (t *TokenHasherAdapter) Compare(hashed_token string, plain_text_token string) (bool, error){
	hashed_bytes:=sha256.Sum256([]byte(plain_text_token))
	hashed_hex:=hex.EncodeToString(hashed_bytes[:])
	
	return hashed_token==hashed_hex, nil
}