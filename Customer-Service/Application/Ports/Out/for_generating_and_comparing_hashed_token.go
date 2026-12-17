package OutputForts

import "time"

type Token struct {
	PlainTextToken string
	HashedToken    string
	ExpiresAt time.Time
}

type ForGeneratingAndComparingHashedToken interface {
	GenerateHashedToken(time_to_live time.Duration) (Token, error)
	Compare(hashed_token string, plain_text_token string) (bool, error)
}