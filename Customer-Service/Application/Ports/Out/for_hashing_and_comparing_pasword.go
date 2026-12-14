package OutputForts

type ForHasingAndComparingPassword interface {
	HashPassword(pass string) (string, error)
	Compare(hashed_pass string, plain_pass string) (bool, error)
}