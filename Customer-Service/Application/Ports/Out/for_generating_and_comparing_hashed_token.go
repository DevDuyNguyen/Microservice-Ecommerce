package OutputForts

type Token struct {
	PlainTextToken string
	HashedToken    string
}

type ForGeneratingAndComparingHashedToken interface {
	GenerateHashedToken(pass string) (Token, error)
	Compare(hashed_token string, plain_text_token string) (bool, error)
}